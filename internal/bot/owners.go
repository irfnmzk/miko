package bot

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const sourceCreated = "created"

var errNotYourBot = problem.New("Only the bot's owner can do this.")

func (service *Service) ownBot(ctx context.Context, id string) (store.Bot, error) {
	record, err := service.options.Store.Bot(ctx, id)
	if err != nil {
		return store.Bot{}, err
	}
	if current, found := member.Current(ctx); found && current.ID != record.OwnerID {
		return store.Bot{}, errNotYourBot
	}
	return record, nil
}

func (service *Service) RequireOwnBot(ctx context.Context, id string) error {
	_, err := service.ownBot(ctx, id)
	return err
}

func (service *Service) checkNewBot(ctx context.Context, ownerID string) error {
	if service.options.CheckNewBot == nil {
		return nil
	}
	return service.options.CheckNewBot(ctx, ownerID)
}

func (service *Service) introduceOwner(ctx context.Context, record store.Bot) {
	owner, err := service.options.Store.Member(ctx, record.OwnerID)
	if err != nil || owner.Name == "" {
		return
	}
	text := fmt.Sprintf("# About the person I work for\n\nName: %s\n", owner.Name)
	service.saveIdentity(ctx, record.ID, identityUser, text, sourceCreated)
}

func (service *Service) publicView(full api.Bot) api.Bot {
	return api.Bot{
		ID:        full.ID,
		OwnerID:   full.OwnerID,
		Name:      full.Name,
		Picture:   full.Picture,
		SessionID: full.SessionID,
		Shared:    full.Shared,
		Running:   full.Running,
		WorkingIn: full.WorkingIn,
		Waiting:   []api.WaitingItem{},
		Job:       api.Job{},
		CreatedAt: full.CreatedAt,
		UpdatedAt: full.UpdatedAt,
	}
}

func (service *Service) viewFor(ctx context.Context, record store.Bot, viewerID string) api.Bot {
	full := service.toAPI(ctx, record)
	if viewerID == record.OwnerID {
		return full
	}
	return service.publicView(full)
}

func (service *Service) ArchiveAllOf(ctx context.Context, ownerID string) error {
	records, err := service.options.Store.BotsOf(ctx, ownerID)
	if err != nil {
		return err
	}
	for _, record := range records {
		if err := service.archive(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

func (service *Service) inGuestTurn(ctx context.Context, botID string) bool {
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return true
	}
	return service.options.Sessions.IsGuestTurn(ctx, record.SessionID)
}
