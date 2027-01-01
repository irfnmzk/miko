package vault

import (
	"context"
	"errors"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const activityLimit = 100

var errNotYourBot = problem.New("Only the bot's owner can do this.")

func (service *Service) Vault(ctx context.Context) (api.Vault, error) {
	return service.VaultPage(ctx, activityLimit)
}

func (service *Service) VaultPage(ctx context.Context, limit int) (api.Vault, error) {
	ownerID := member.CurrentID(ctx)
	records, err := service.options.Store.SecretsOf(ctx, ownerID)
	if err != nil {
		return api.Vault{}, err
	}
	bots, err := service.botAccess(ctx, ownerID)
	if err != nil {
		return api.Vault{}, err
	}
	uses, hasOlderActivity, err := service.options.Store.SecretUsesPageOf(ctx, ownerID, "", limit)
	if err != nil {
		return api.Vault{}, err
	}
	vault := api.Vault{
		Secrets:          []api.Secret{},
		Bots:             bots,
		Activity:         []api.SecretUse{},
		HasOlderActivity: hasOlderActivity,
	}
	for _, record := range records {
		vault.Secrets = append(vault.Secrets, toAPISecret(record))
	}
	for _, use := range uses {
		vault.Activity = append(vault.Activity, toAPIUse(use))
	}
	return vault, nil
}

func (service *Service) ActivityPage(ctx context.Context, beforeID string, limit int) (api.SecretUsePage, error) {
	uses, hasOlderActivity, err := service.options.Store.SecretUsesPageOf(
		ctx,
		member.CurrentID(ctx),
		beforeID,
		limit,
	)
	if err != nil {
		return api.SecretUsePage{}, err
	}
	page := api.SecretUsePage{Activity: []api.SecretUse{}, HasOlderActivity: hasOlderActivity}
	for _, use := range uses {
		page.Activity = append(page.Activity, toAPIUse(use))
	}
	return page, nil
}

func (service *Service) botAccess(ctx context.Context, ownerID string) ([]api.BotSecretAccess, error) {
	bots, err := service.options.Store.BotsOf(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	access := []api.BotSecretAccess{}
	for _, bot := range bots {
		allow, err := service.options.Store.AlwaysAllowSecrets(ctx, bot.ID)
		if err != nil {
			return nil, err
		}
		access = append(access, api.BotSecretAccess{BotID: bot.ID, AlwaysAllow: allow})
	}
	return access, nil
}

func (service *Service) Save(ctx context.Context, request api.SaveSecretRequest) (api.Secret, error) {
	record, err := service.save(ctx, member.CurrentID(ctx), request.Name, request.Fields)
	if err != nil {
		return api.Secret{}, err
	}
	return toAPISecret(record), nil
}

func (service *Service) save(ctx context.Context, ownerID string, name string, inputs []api.SecretFieldInput) (store.Secret, error) {
	if err := checkName(name); err != nil {
		return store.Secret{}, err
	}
	fields := make([]api.SecretField, 0, len(inputs))
	for _, input := range inputs {
		fields = append(fields, api.SecretField{Name: input.Name, File: input.File})
	}
	if err := checkFieldNames(fields); err != nil {
		return store.Secret{}, err
	}
	existing, err := service.existing(ctx, ownerID, name)
	if err != nil {
		return store.Secret{}, err
	}
	values, err := valuesFrom(inputs, existing.values)
	if err != nil {
		return store.Secret{}, err
	}
	ciphertext, err := service.seal(values)
	if err != nil {
		return store.Secret{}, err
	}
	now := service.options.Now()
	record := store.Secret{
		ID:         existing.record.ID,
		OwnerID:    ownerID,
		Name:       name,
		Site:       values[api.SecretFieldSite],
		Fields:     encodeFields(fields),
		Ciphertext: ciphertext,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if record.ID == "" {
		record.ID = newID()
	}
	if err := service.options.Store.SaveSecret(ctx, record); err != nil {
		return store.Secret{}, err
	}
	service.publishVault(ownerID)
	return record, nil
}

func (service *Service) existing(ctx context.Context, ownerID string, name string) (opened, error) {
	record, err := service.options.Store.SecretByName(ctx, ownerID, name)
	if errors.Is(err, store.ErrNotFound) {
		return opened{values: map[string]string{}}, nil
	}
	if err != nil {
		return opened{}, err
	}
	return service.open(record)
}

func valuesFrom(inputs []api.SecretFieldInput, current map[string]string) (map[string]string, error) {
	values := map[string]string{}
	for _, input := range inputs {
		value := input.Value
		if input.Keep {
			kept, found := current[input.Name]
			if !found {
				return nil, problem.New("Type a value for " + input.Name + ".")
			}
			value = kept
		}
		if value == "" {
			return nil, problem.New("Type a value for " + input.Name + ".")
		}
		if err := checkValue(input.Name, value); err != nil {
			return nil, err
		}
		values[input.Name] = value
	}
	return values, nil
}

func (service *Service) Delete(ctx context.Context, id string) error {
	ownerID := member.CurrentID(ctx)
	if err := service.options.Store.DeleteSecret(ctx, ownerID, id); err != nil {
		return err
	}
	service.publishVault(ownerID)
	return nil
}

func (service *Service) SetAlwaysAllow(ctx context.Context, botID string, allow bool) error {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	if bot.OwnerID != member.CurrentID(ctx) {
		return errNotYourBot
	}
	if err := service.options.Store.SetAlwaysAllowSecrets(ctx, botID, allow); err != nil {
		return err
	}
	service.publishVault(bot.OwnerID)
	return nil
}

func (service *Service) RemoveAllOf(ctx context.Context, ownerID string) error {
	return service.options.Store.DeleteSecretsOf(ctx, ownerID)
}
