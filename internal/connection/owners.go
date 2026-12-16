package connection

import (
	"context"

	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

var (
	errNotYourConnection = problem.New("That connection belongs to someone else.")
	errNotYourBot        = problem.New("Only the bot's owner can do this.")
)

func (service *Service) owned(ctx context.Context, id string) (store.Connection, error) {
	connection, err := service.options.Store.Connection(ctx, id)
	if err != nil {
		return store.Connection{}, err
	}
	if connection.OwnerID != member.CurrentID(ctx) {
		return store.Connection{}, errNotYourConnection
	}
	return connection, nil
}

func (service *Service) requireOwnBot(ctx context.Context, botID string) (store.Bot, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return store.Bot{}, err
	}
	if bot.OwnerID != member.CurrentID(ctx) {
		return store.Bot{}, errNotYourBot
	}
	return bot, nil
}

func (service *Service) ownerOfBot(ctx context.Context, botID string) (string, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	return bot.OwnerID, nil
}

func (service *Service) RemoveAllOf(ctx context.Context, ownerID string) error {
	connections, err := service.options.Store.Connections(ctx, ownerID)
	if err != nil {
		return err
	}
	for _, connection := range connections {
		if err := service.remove(ctx, connection); err != nil {
			return err
		}
	}
	return nil
}
