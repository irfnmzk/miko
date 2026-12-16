package vault

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

const waitForForm = "The user sees a secure form for %s. End your turn now without another message; you get a new message when they save it or close it."

func (service *Service) ListForBot(ctx context.Context, botID string) (string, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	records, err := service.options.Store.SecretsOf(ctx, bot.OwnerID)
	if err != nil {
		return "", err
	}
	if len(records) == 0 {
		return "You have no secrets yet. Ask the user for one with request_secret.", nil
	}
	lines := []string{}
	for _, record := range records {
		line := record.Name + ": " + fieldList(fieldsOf(record))
		if record.Site != "" {
			line += " (site " + record.Site + ")"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

func (service *Service) RequestSecret(ctx context.Context, botID string, name string, fields []api.SecretField) (string, error) {
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return "", err
	}
	if err := checkFieldNames(fields); err != nil {
		return "", err
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	card := api.SecretCard{BotID: botID, Action: api.SecretCardSave, Secret: name, Fields: fields}
	if err := service.postCard(ctx, bot, "Save "+name, card); err != nil {
		return "", err
	}
	return fmt.Sprintf(waitForForm, name), nil
}
