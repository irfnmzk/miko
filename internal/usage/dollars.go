package usage

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) Dollars(ctx context.Context) (api.DollarSpending, error) {
	now := service.options.Now()
	since := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	memberID := member.CurrentID(ctx)
	spending := api.DollarSpending{Since: since.Format(dayLayout), Bots: []api.Spend{}, Groups: []api.Spend{}, People: []api.Spend{}}
	bots, err := service.options.Store.SpendByBot(ctx, store.UnitDollars, memberID, since)
	if err != nil {
		return api.DollarSpending{}, err
	}
	groups, err := service.options.Store.SpendByGroup(ctx, store.UnitDollars, memberID, since)
	if err != nil {
		return api.DollarSpending{}, err
	}
	spending.Bots, spending.Groups = spends(bots), spends(groups)
	if member.RequireOwner(ctx) == nil {
		people, err := service.options.Store.SpendByMember(ctx, store.UnitDollars, since)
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
