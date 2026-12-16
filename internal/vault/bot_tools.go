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
		return "You have no secrets yet. Ask the user for a website login with request_login, or for keys and tokens with request_secret.", nil
	}
	lines := []string{}
	for _, record := range records {
		lines = append(lines, record.Name+": "+describeForBot(record.Site, fieldsOf(record)))
	}
	return strings.Join(lines, "\n"), nil
}

func describeForBot(site string, fields []api.SecretField) string {
	parts := []string{}
	if kindOf(fields) == api.SecretKindLogin {
		login := "login for " + site
		if hasField(fields, api.SecretFieldTOTP) {
			login += " with authenticator code"
		}
		parts = append(parts, login)
	}
	if environment := envFields(fields); len(environment) > 0 {
		parts = append(parts, fieldList(environment))
	}
	return strings.Join(parts, "; ")
}

func envFields(fields []api.SecretField) []api.SecretField {
	environment := []api.SecretField{}
	for _, field := range fields {
		if !isReserved(field.Name) {
			environment = append(environment, field)
		}
	}
	return environment
}

func (service *Service) RequestSecret(ctx context.Context, botID string, name string, fields []api.SecretField) (string, error) {
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return "", err
	}
	if reserved := firstReserved(fields); reserved != "" {
		return "", fmt.Errorf("%s belongs to a website login; ask for logins with request_login(name, site) and keep request_secret for keys and tokens", reserved)
	}
	if err := checkFieldNames(fields); err != nil {
		return "", err
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	card := api.SecretCard{BotID: botID, Action: api.SecretCardSave, Secret: name, SecretKind: api.SecretKindSecret, Fields: fields}
	if err := service.postCard(ctx, bot, "Save "+name, card); err != nil {
		return "", err
	}
	return fmt.Sprintf(waitForForm, name), nil
}
