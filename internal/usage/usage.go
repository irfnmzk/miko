package usage

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	cacheLifetime = time.Minute
	dayLayout     = "2006-01-02"
)

type Options struct {
	Agent string
	Read  func(ctx context.Context) (harness.Usage, error)
	Store *store.Store
	Now   func() time.Time
}

type Service struct {
	options   Options
	mutex     sync.Mutex
	last      api.Usage
	checkedAt time.Time
}

func New(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options}
}

func (service *Service) Current(ctx context.Context, fresh bool) api.Usage {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if fresh || service.checkedAt.IsZero() || service.options.Now().Sub(service.checkedAt) >= cacheLifetime {
		service.checkedAt = service.options.Now()
		service.last = service.read(ctx)
	}
	current := service.last
	service.addSpending(ctx, &current)
	return current
}

func (service *Service) read(ctx context.Context) api.Usage {
	checkedAt := service.checkedAt.UTC().Format(time.RFC3339Nano)
	read, err := service.options.Read(ctx)
	if err != nil {
		return api.Usage{Agent: service.options.Agent, Problem: err.Error(), Details: []string{}, CheckedAt: checkedAt}
	}
	return api.Usage{
		Available: true,
		Agent:     service.options.Agent,
		Plan:      read.Plan,
		ResetsOn:  read.ResetsOn,
		Used:      read.Used,
		Included:  read.Included,
		Percent:   read.Percent,
		Details:   read.Details,
		CheckedAt: checkedAt,
	}
}

func (service *Service) addSpending(ctx context.Context, usage *api.Usage) {
	usage.Bots, usage.Groups = []api.Spend{}, []api.Spend{}
	if service.options.Store == nil {
		return
	}
	since := periodStart(usage.ResetsOn, service.options.Now())
	usage.Since = since.Format(dayLayout)
	if first, found, err := service.options.Store.FirstTurnCost(ctx); err == nil && found {
		usage.Counting = first.Local().Format(dayLayout)
	}
	bots, err := service.options.Store.CreditsByBot(ctx, since)
	if err != nil {
		log.Print(err)
	}
	groups, err := service.options.Store.CreditsByGroup(ctx, since)
	if err != nil {
		log.Print(err)
	}
	usage.Bots, usage.Groups = spends(bots), spends(groups)
}

func periodStart(resetsOn string, now time.Time) time.Time {
	reset, err := time.ParseInLocation(dayLayout, resetsOn, now.Location())
	if err != nil {
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}
	return reset.AddDate(0, -1, 0)
}

func spends(totals []store.NamedCredits) []api.Spend {
	converted := make([]api.Spend, 0, len(totals))
	for _, total := range totals {
		converted = append(converted, api.Spend{ID: total.ID, Name: total.Name, Credits: total.Credits})
	}
	return converted
}
