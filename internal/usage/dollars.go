package usage

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
)

func (service *Service) Dollars(ctx context.Context, harnessID string) (api.DollarSpending, error) {
	now := service.options.Now()
	since := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	memberID := member.CurrentID(ctx)
	spending := api.DollarSpending{Since: since.Format(dayLayout), Bots: []api.Spend{}, People: []api.Spend{}}
	bots, err := service.options.Store.SpendByBot(ctx, harnessID, memberID, since)
	if err != nil {
		return api.DollarSpending{}, err
	}
	spending.Bots = spends(bots)
	if member.RequireOwner(ctx) == nil {
		people, err := service.options.Store.SpendByMember(ctx, harnessID, since)
		if err != nil {
			return api.DollarSpending{}, err
		}
		spending.People = spends(people)
	}
	for _, bot := range spending.Bots {
		spending.Total += bot.Credits
	}
	return spending, nil
}
