package session

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerCardAnswered = "the user answered your card"
	approvalAllow       = "allow"
	approvalDeny        = "deny"
	maxAnswerCharacters = 2000
)

var ErrCardAnswered = problem.New("This card is already answered.")

type CardRequest struct {
	ChatSessionID string
	BotSessionID  string
	BotID         string
	Text          string
	Choices       []string
}

type cardPayload struct {
	State        api.CardState `json:"state"`
	Choices      []string      `json:"choices,omitempty"`
	Answer       string        `json:"answer,omitempty"`
	BotID        string        `json:"botId,omitempty"`
	BotSessionID string        `json:"botSessionId,omitempty"`
}

func (service *Service) RequestApproval(ctx context.Context, request CardRequest) (store.Item, error) {
	return service.addCard(ctx, store.ItemApproval, request)
}

func (service *Service) AskUser(ctx context.Context, request CardRequest) (store.Item, error) {
	return service.addCard(ctx, store.ItemQuestion, request)
}

func (service *Service) addCard(ctx context.Context, kind store.ItemKind, request CardRequest) (store.Item, error) {
	if _, err := service.options.Store.Session(ctx, request.ChatSessionID); err != nil {
		return store.Item{}, err
	}
	card := service.newItem(request.ChatSessionID, kind)
	card.Role = store.RoleAssistant
	card.Text = strings.TrimSpace(request.Text)
	card.Payload = encode(cardPayload{
		State:        api.CardPending,
		Choices:      request.Choices,
		BotID:        request.BotID,
		BotSessionID: request.BotSessionID,
	})
	if err := service.addItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, request.ChatSessionID)
	return card, nil
}

func (service *Service) AnswerCard(ctx context.Context, chatSessionID string, itemID string, answer string) (store.Item, error) {
	card, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return store.Item{}, err
	}
	if card.SessionID != chatSessionID || (card.Kind != store.ItemApproval && card.Kind != store.ItemQuestion) {
		return store.Item{}, store.ErrNotFound
	}
	payload := decodeCard(card.Payload)
	if payload.State != api.CardPending {
		return store.Item{}, ErrCardAnswered
	}
	if err := settleCard(&payload, card.Kind, strings.TrimSpace(answer)); err != nil {
		return store.Item{}, err
	}
	card.Payload = encode(payload)
	card.UpdatedAt = service.options.Now()
	if err := service.updateItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, chatSessionID)
	service.continueWith(ctx, payload.BotSessionID, service.cardContinuation(ctx, card, payload))
	return card, nil
}

func settleCard(payload *cardPayload, kind store.ItemKind, answer string) error {
	if kind == store.ItemApproval {
		switch answer {
		case approvalAllow:
			payload.State = api.CardAllowed
		case approvalDeny:
			payload.State = api.CardDenied
		default:
			return problem.New("Answer allow or deny.")
		}
		return nil
	}
	if answer == "" {
		return problem.New("Write an answer.")
	}
	if len([]rune(answer)) > maxAnswerCharacters {
		return problem.New("Keep the answer under 2000 characters.")
	}
	payload.State = api.CardAnswered
	payload.Answer = answer
	return nil
}

func (service *Service) cardContinuation(ctx context.Context, card store.Item, payload cardPayload) continuation {
	text := cardAnswerNote(card.Text, payload)
	if card.SessionID != payload.BotSessionID {
		text += service.groupNote(ctx, card.SessionID, "card")
	}
	return continuation{trigger: TriggerCardAnswered, text: text}
}

func cardAnswerNote(text string, payload cardPayload) string {
	switch payload.State {
	case api.CardAllowed:
		return fmt.Sprintf("The user allowed: %s\nGo ahead with it.", text)
	case api.CardDenied:
		return fmt.Sprintf("The user denied: %s\nDo not do it. Continue without it, or tell the user what you need instead.", text)
	}
	return fmt.Sprintf("You asked the user: %s\nThey answered: %s", text, payload.Answer)
}

func (service *Service) groupNote(ctx context.Context, chatSessionID string, thing string) string {
	chat, err := service.options.Store.Session(ctx, chatSessionID)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("\nThe %s was in the group %s; post your reply there with send_to_chat.", thing, chat.Title)
}

func (service *Service) HasPendingCard(ctx context.Context, sessionID string) bool {
	items, err := service.options.Store.Items(ctx, sessionID)
	if err != nil {
		return false
	}
	for _, item := range items {
		if isPendingCard(item) {
			return true
		}
	}
	return false
}

func isPendingCard(item store.Item) bool {
	switch item.Kind {
	case store.ItemTakeover:
		return decodeTakeover(item.Payload).State == api.TakeoverPending
	case store.ItemApproval, store.ItemQuestion:
		return decodeCard(item.Payload).State == api.CardPending
	}
	return false
}

func decodeCard(payload string) cardPayload {
	decoded := cardPayload{State: api.CardPending}
	json.Unmarshal([]byte(payload), &decoded)
	return decoded
}

func toAPICard(payload string) *api.Card {
	decoded := decodeCard(payload)
	choices := decoded.Choices
	if choices == nil {
		choices = []string{}
	}
	return &api.Card{State: decoded.State, Choices: choices, Answer: decoded.Answer, BotID: decoded.BotID}
}
