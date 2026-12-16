package vault

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

func (service *Service) RequestLogin(ctx context.Context, botID string, name string, site string, authenticator bool) (string, error) {
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return "", err
	}
	address, err := siteAddress(site)
	if err != nil {
		return "", err
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	card := api.SecretCard{
		BotID:      botID,
		Action:     api.SecretCardSave,
		Secret:     name,
		SecretKind: api.SecretKindLogin,
		Site:       address,
		Fields:     loginFields(authenticator),
	}
	if err := service.postCard(ctx, bot, "Log in to "+siteHost(address), card); err != nil {
		return "", err
	}
	return fmt.Sprintf(waitForForm, name), nil
}

func siteAddress(site string) (string, error) {
	site = strings.TrimSpace(site)
	if !strings.Contains(site, "://") {
		site = "https://" + site
	}
	if err := checkSite(site); err != nil {
		return "", err
	}
	parsed, _ := url.Parse(site)
	return parsed.Scheme + "://" + parsed.Host, nil
}

func siteHost(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}
	return strings.TrimPrefix(parsed.Hostname(), "www.")
}

func loginFields(authenticator bool) []api.SecretField {
	fields := []api.SecretField{{Name: api.SecretFieldUser}, {Name: api.SecretFieldPassword}}
	if authenticator {
		fields = append(fields, api.SecretField{Name: api.SecretFieldTOTP})
	}
	return fields
}

func kindOf(fields []api.SecretField) api.SecretKind {
	if hasField(fields, api.SecretFieldPassword) {
		return api.SecretKindLogin
	}
	return api.SecretKindSecret
}

func formInputs(card api.SecretCard, typed []api.SecretFieldInput) []api.SecretFieldInput {
	values := map[string]string{}
	for _, input := range typed {
		values[input.Name] = input.Value
	}
	inputs := []api.SecretFieldInput{}
	if card.SecretKind == api.SecretKindLogin {
		inputs = append(inputs, api.SecretFieldInput{Name: api.SecretFieldSite, Value: card.Site})
	}
	for _, field := range card.Fields {
		value := values[field.Name]
		if field.Name == api.SecretFieldTOTP && value == "" {
			continue
		}
		inputs = append(inputs, api.SecretFieldInput{Name: field.Name, File: field.File, Value: value})
	}
	return inputs
}

func firstReserved(fields []api.SecretField) string {
	for _, field := range fields {
		if isReserved(field.Name) {
			return field.Name
		}
	}
	return ""
}
