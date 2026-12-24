package bot

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) Order(ctx context.Context, request api.BotOrderRequest) error {
	botIDs, err := service.ownBotIDs(ctx, request.BotIDs)
	if err != nil {
		return err
	}
	if !request.Pinned {
		if err := checkSection(ctx, service.options.Store, request.SectionID); err != nil {
			return err
		}
	}
	place := store.BotPlace{Pinned: request.Pinned, SectionID: request.SectionID}
	if err := service.options.Store.OrderBots(ctx, member.CurrentID(ctx), place, botIDs); err != nil {
		return err
	}
	for _, botID := range botIDs {
		service.PublishBot(ctx, botID)
	}
	return nil
}

func (service *Service) ownBotIDs(ctx context.Context, requested []string) ([]string, error) {
	if len(requested) == 0 {
		return nil, problem.New("Choose the bots to order.")
	}
	seen := map[string]bool{}
	botIDs := make([]string, 0, len(requested))
	for _, botID := range requested {
		if seen[botID] {
			return nil, problem.New("Each bot can appear only once.")
		}
		seen[botID] = true
		if _, err := service.ownBot(ctx, botID); err != nil {
			return nil, err
		}
		botIDs = append(botIDs, botID)
	}
	return botIDs, nil
}
