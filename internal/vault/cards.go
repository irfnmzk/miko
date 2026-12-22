package vault

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

var errNotThisAction = problem.New("This card doesn't take that answer.")

type cardContext struct {
	item store.Item
	card api.SecretCard
	bot  store.Bot
}

func (service *Service) ownCard(ctx context.Context, itemID string) (cardContext, error) {
	item, card, err := service.options.Cards.Find(ctx, itemID)
	if err != nil {
		return cardContext{}, err
	}
	bot, err := service.options.Store.Bot(ctx, card.BotID)
	if err != nil {
		return cardContext{}, err
	}
	if service.options.Cards.RequireActor != nil {
		if err := service.options.Cards.RequireActor(ctx, item); err != nil {
			return cardContext{}, err
		}
	} else if bot.OwnerID != member.CurrentID(ctx) {
		return cardContext{}, errNotYourBot
	}
	return cardContext{item: item, card: card, bot: bot}, nil
}

func (service *Service) Approve(ctx context.Context, itemID string, always bool) error {
	current, err := service.ownCard(ctx, itemID)
	if err != nil {
		return err
	}
	if current.card.Action != api.SecretCardUse {
		return errNotThisAction
	}
	record, err := service.options.Store.SecretByName(ctx, current.bot.OwnerID, current.card.Secret)
	if err != nil {
		return err
	}
	if always {
		if err := service.options.Store.SetAlwaysAllowSecrets(ctx, current.bot.ID, true); err != nil {
			return err
		}
		service.publishVault(current.bot.OwnerID)
	}
	service.addGrant(grant{botID: current.bot.ID, secretID: record.ID, kind: current.card.Kind})
	note := fmt.Sprintf("The user allowed you to use the secret %s. Call %s with %s again now.", record.Name, toolOf(current.card.Kind), record.Name)
	return service.settle(ctx, current, api.SecretCardApproved, note)
}

func (service *Service) Reject(ctx context.Context, itemID string) error {
	current, err := service.ownCard(ctx, itemID)
	if err != nil {
		return err
	}
	if current.card.Action == api.SecretCardSave {
		note := fmt.Sprintf("The user closed the form for %s without saving. Ask in the chat what to do instead.", current.card.Secret)
		return service.settle(ctx, current, api.SecretCardRejected, note)
	}
	record, err := service.options.Store.SecretByName(ctx, current.bot.OwnerID, current.card.Secret)
	if err == nil {
		service.recordUse(ctx, current.bot, record, current.card.Kind, api.SecretRejected)
	}
	note := fmt.Sprintf("The user rejected using the secret %s. Don't try it again; ask in the chat what to do instead.", current.card.Secret)
	return service.settle(ctx, current, api.SecretCardRejected, note)
}

func (service *Service) FillForm(ctx context.Context, itemID string, fields []api.SecretFieldInput) error {
	current, err := service.ownCard(ctx, itemID)
	if err != nil {
		return err
	}
	if current.card.Action != api.SecretCardSave {
		return errNotThisAction
	}
	record, err := service.save(ctx, current.bot.OwnerID, current.card.Secret, formInputs(current.card, fields))
	if err != nil {
		return err
	}
	note := fmt.Sprintf("The user saved the secret %s with the fields %s. Use it with %s.", record.Name, fieldList(fieldsOf(record)), toolsFor(fieldsOf(record)))
	return service.settle(ctx, current, api.SecretCardSaved, note)
}

func (service *Service) settle(ctx context.Context, current cardContext, state api.SecretCardState, note string) error {
	if _, err := service.options.Cards.Settle(ctx, current.item.ID, state, note); err != nil {
		return err
	}
	service.botChanged(ctx, current.bot.ID)
	return nil
}

func toolOf(kind api.SecretUseKind) string {
	if kind == api.SecretUseSignIn {
		return "sign_in"
	}
	return "use_secret"
}

func toolsFor(fields []api.SecretField) string {
	tools := []string{}
	if hasField(fields, api.SecretFieldPassword) {
		tools = append(tools, "sign_in")
	}
	if hasEnvFields(fields) {
		tools = append(tools, "use_secret")
	}
	if len(tools) == 0 {
		return "nothing yet: it has no password and no env fields"
	}
	return strings.Join(tools, " or ")
}

func hasField(fields []api.SecretField, name string) bool {
	for _, field := range fields {
		if field.Name == name {
			return true
		}
	}
	return false
}

func fieldList(fields []api.SecretField) string {
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		name := field.Name
		if field.File {
			name += " (file)"
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}
