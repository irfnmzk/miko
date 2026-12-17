package vault

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/agent/login"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	grantLimit  = 15 * time.Minute
	waitForCard = "The user sees an approval card. End your turn now without another message; you get a new message when they answer."
)

type grant struct {
	botID    string
	secretID string
	kind     api.SecretUseKind
}

func (service *Service) UseSecret(ctx context.Context, botID string, name string) (string, error) {
	bot, secret, err := service.secretOfBot(ctx, botID, name)
	if err != nil {
		return "", err
	}
	if !hasEnvFields(secret.fields) {
		return "", fmt.Errorf("%s has no env or file fields to arm; use sign_in for site, username and password", name)
	}
	allowed, err := service.approve(ctx, bot, secret, api.SecretUseEnv)
	if err != nil || !allowed {
		return waitForCard, err
	}
	names, err := service.arm(ctx, botID, chatOf(ctx, bot).BotSessionID, secret)
	if err != nil {
		return "", err
	}
	return armedText(name, names, fileFieldNames(secret.fields)), nil
}

func (service *Service) SignIn(ctx context.Context, botID string, name string) (string, error) {
	bot, secret, err := service.secretOfBot(ctx, botID, name)
	if err != nil {
		return "", err
	}
	if err := checkLoginFields(secret); err != nil {
		return "", err
	}
	allowed, err := service.approve(ctx, bot, secret, api.SecretUseSignIn)
	if err != nil || !allowed {
		return waitForCard, err
	}
	request, err := service.loginRequest(botID, secret)
	if err != nil {
		return "", err
	}
	if service.options.Computers.FillLogin == nil {
		return "", errors.New("signing in is not available")
	}
	return service.options.Computers.FillLogin(ctx, botID, request)
}

func (service *Service) loginRequest(botID string, secret opened) ([]byte, error) {
	request := login.Request{
		Site:     secret.values[api.SecretFieldSite],
		Username: secret.values[api.SecretFieldUser],
		Password: secret.values[api.SecretFieldPassword],
	}
	if seed := secret.values[api.SecretFieldTOTP]; seed != "" {
		code, err := totpCode(seed, service.options.Now())
		if err != nil {
			return nil, err
		}
		request.Code = code
	}
	service.mutex.Lock()
	service.remember(botID, secret.record.Name, api.SecretField{Name: api.SecretFieldPassword}, request.Password)
	service.remember(botID, secret.record.Name, api.SecretField{Name: api.SecretFieldTOTP}, request.Code)
	service.mutex.Unlock()
	encoded, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode the login: %w", err)
	}
	return encoded, nil
}

func checkLoginFields(secret opened) error {
	missing := []string{}
	for _, field := range []string{api.SecretFieldSite, api.SecretFieldUser, api.SecretFieldPassword} {
		if secret.values[field] == "" {
			missing = append(missing, field)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s has no %s; sign_in needs site, username and password. Ask for them with request_login", secret.record.Name, strings.Join(missing, ", "))
	}
	return nil
}

func hasEnvFields(fields []api.SecretField) bool {
	for _, field := range fields {
		if !isReserved(field.Name) {
			return true
		}
	}
	return false
}

func fileFieldNames(fields []api.SecretField) []string {
	names := []string{}
	for _, field := range fields {
		if field.File {
			names = append(names, field.Name)
		}
	}
	return names
}

func (service *Service) secretOfBot(ctx context.Context, botID string, name string) (store.Bot, opened, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return store.Bot{}, opened{}, err
	}
	record, err := service.options.Store.SecretByName(ctx, bot.OwnerID, strings.TrimSpace(name))
	if errors.Is(err, store.ErrNotFound) {
		return store.Bot{}, opened{}, fmt.Errorf("there is no secret named %q; list_secrets shows yours; request_login asks the user for a website login and request_secret for keys and tokens", name)
	}
	if err != nil {
		return store.Bot{}, opened{}, err
	}
	secret, err := service.open(record)
	return bot, secret, err
}

func (service *Service) approve(ctx context.Context, bot store.Bot, secret opened, kind api.SecretUseKind) (bool, error) {
	approval, allowed, err := service.approvalFor(ctx, bot, secret, kind)
	if err != nil {
		return false, err
	}
	if !allowed {
		return false, service.askToUse(ctx, bot, secret, kind)
	}
	return true, service.recordUse(ctx, bot, secret.record, kind, approval)
}

func (service *Service) approvalFor(ctx context.Context, bot store.Bot, secret opened, kind api.SecretUseKind) (api.SecretApproval, bool, error) {
	if service.hasGrant(grant{botID: bot.ID, secretID: secret.record.ID, kind: kind}) {
		return api.SecretApproved, true, nil
	}
	if service.options.Cards.IsGuestTurn(ctx, chatOf(ctx, bot).BotSessionID) {
		return "", false, nil
	}
	always, err := service.options.Store.AlwaysAllowSecrets(ctx, bot.ID)
	if err != nil {
		return "", false, err
	}
	return api.SecretAutomatic, always, nil
}

func (service *Service) hasGrant(key grant) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	until, found := service.grants[key]
	if found && !service.options.Now().Before(until) {
		delete(service.grants, key)
		return false
	}
	return found
}

func (service *Service) addGrant(key grant) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.grants[key] = service.options.Now().Add(grantLimit)
}

func (service *Service) askToUse(ctx context.Context, bot store.Bot, secret opened, kind api.SecretUseKind) error {
	text := "Use " + secret.record.Name + "?"
	if kind == api.SecretUseSignIn {
		text = "Sign in with " + secret.record.Name + "?"
	}
	card := api.SecretCard{BotID: bot.ID, Action: api.SecretCardUse, Secret: secret.record.Name, Kind: kind, Fields: secret.fields}
	return service.postCard(ctx, bot, text, card)
}

func (service *Service) postCard(ctx context.Context, bot store.Bot, text string, card api.SecretCard) error {
	chat := chatOf(ctx, bot)
	_, err := service.options.Cards.Add(ctx, session.SecretCardRequest{
		ChatSessionID: chat.ChatSessionID,
		BotSessionID:  chat.BotSessionID,
		Text:          text,
		Card:          card,
	})
	if err != nil {
		return err
	}
	if chat.CardPosted != nil {
		chat.CardPosted(text)
	}
	service.botChanged(ctx, bot.ID)
	return nil
}

func (service *Service) recordUse(ctx context.Context, bot store.Bot, record store.Secret, kind api.SecretUseKind, approval api.SecretApproval) error {
	err := service.options.Store.AddSecretUse(ctx, store.SecretUse{
		ID:         newID(),
		OwnerID:    bot.OwnerID,
		SecretID:   record.ID,
		SecretName: record.Name,
		BotID:      bot.ID,
		Kind:       string(kind),
		Approval:   string(approval),
		CreatedAt:  service.options.Now(),
	})
	if err != nil {
		return err
	}
	service.publishVault(bot.OwnerID)
	return nil
}
