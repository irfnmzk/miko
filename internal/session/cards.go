package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerCardAnswered = "the user answered your card"
	approvalAllow       = "allow"
	approvalDeny        = "deny"
	signInDone          = "done"
	signInSkip          = "skip"
	maxAnswerCharacters = 2000
)

var ErrCardAnswered = problem.New("This card is already answered.")

var ErrApprovalAlreadyAsked = errors.New("you already asked the user for approval in this turn; end your turn now and wait for their answer")

type CardRequest struct {
	ChatSessionID string
	BotSessionID  string
	BotID         string
	Text          string
	Choices       []string
	ToolCall      *HeldToolCall
	SignIn        *api.SignInLink
}

type HeldToolCall struct {
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	Icon      string          `json:"icon,omitempty"`
}

type ToolCallRunner func(ctx context.Context, botID string, call HeldToolCall) string

type cardPayload struct {
	State        api.CardState   `json:"state"`
	Choices      []string        `json:"choices,omitempty"`
	Answer       string          `json:"answer,omitempty"`
	BotID        string          `json:"botId,omitempty"`
	BotSessionID string          `json:"botSessionId,omitempty"`
	ToolCall     *HeldToolCall   `json:"toolCall,omitempty"`
	SignIn       *api.SignInLink `json:"signIn,omitempty"`
	Proposal     bool            `json:"proposal,omitempty"`
}

func (service *Service) RequestApproval(ctx context.Context, request CardRequest) (store.Item, error) {
	if current := service.runningTurn(request.BotSessionID); current != nil && !current.takeApproval() {
		return store.Item{}, ErrApprovalAlreadyAsked
	}
	return service.addCard(ctx, store.ItemApproval, request)
}

func (service *Service) RequestSignIn(ctx context.Context, request CardRequest) (store.Item, error) {
	return service.addCard(ctx, store.ItemSignIn, request)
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
		ToolCall:     request.ToolCall,
		SignIn:       request.SignIn,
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
	if card.SessionID != chatSessionID || !isAnswerableCard(card.Kind) {
		return store.Item{}, store.ErrNotFound
	}
	if err := service.requireCardOwner(ctx, card); err != nil {
		return store.Item{}, err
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
	if payload.State == api.CardAllowed && payload.ToolCall != nil {
		go service.runHeldToolCall(card, payload)
		return card, nil
	}
	service.continueWith(ctx, payload.BotSessionID, service.cardContinuation(ctx, card, payload))
	return card, nil
}

func (service *Service) SetToolCallRunner(runner ToolCallRunner) {
	service.toolCallRunner = runner
}

func (service *Service) runHeldToolCall(card store.Item, payload cardPayload) {
	ctx := context.Background()
	result := "miko cannot run outside tools right now."
	if service.toolCallRunner != nil {
		result = service.toolCallRunner(ctx, payload.BotID, *payload.ToolCall)
	}
	note := fmt.Sprintf("The user allowed: %s\nmiko ran it for you. The result:\n%s", card.Text, result)
	service.continueWith(ctx, payload.BotSessionID, service.continuationWithNote(ctx, card.SessionID, payload.BotSessionID, note))
}

func (service *Service) skipCardsAnsweredByWriting(ctx context.Context, chatSessionID string) []string {
	record, err := service.options.Store.Session(ctx, chatSessionID)
	if err != nil || record.Location != LocationBot {
		return nil
	}
	items, err := service.options.Store.Items(ctx, chatSessionID)
	if err != nil {
		return nil
	}
	skipped := []string{}
	for _, item := range items {
		if !isPendingCard(item) {
			continue
		}
		item.Payload = skippedPayload(item)
		item.UpdatedAt = service.options.Now()
		if service.updateItem(ctx, item) == nil {
			skipped = append(skipped, item.Text)
		}
	}
	return skipped
}

func (service *Service) AnsweredByWritingSince(ctx context.Context, chatSessionID string, call HeldToolCall, since time.Time) bool {
	items, err := service.options.Store.Items(ctx, chatSessionID)
	if err != nil {
		return false
	}
	for _, item := range items {
		if item.Kind != store.ItemApproval || item.UpdatedAt.Before(since) {
			continue
		}
		payload := decodeCard(item.Payload)
		if payload.State == api.CardSkipped && sameToolCall(payload.ToolCall, call) {
			return true
		}
	}
	return false
}

func sameToolCall(held *HeldToolCall, call HeldToolCall) bool {
	return held != nil && held.Tool == call.Tool && bytes.Equal(held.Arguments, call.Arguments)
}

func (service *Service) pendingCardTexts(ctx context.Context, chatSessionID string) []string {
	items, err := service.options.Store.Items(ctx, chatSessionID)
	if err != nil {
		return nil
	}
	texts := []string{}
	for _, item := range items {
		if isPendingCard(item) {
			texts = append(texts, item.Text)
		}
	}
	return texts
}

func skippedPayload(item store.Item) string {
	switch item.Kind {
	case store.ItemTakeover:
		payload := decodeTakeover(item.Payload)
		payload.State = api.TakeoverSkipped
		return encode(payload)
	case store.ItemConnection:
		payload := decodeConnectionCard(item.Payload)
		payload.State = api.ConnectionCardDismissed
		return encode(payload)
	case store.ItemComputer:
		payload := decodeComputerCard(item.Payload)
		payload.State = api.ComputerCardRejected
		return encode(payload)
	case store.ItemSecret:
		payload := decodeSecretCard(item.Payload)
		payload.State = api.SecretCardRejected
		return encode(payload)
	}
	payload := decodeCard(item.Payload)
	payload.State = api.CardSkipped
	return encode(payload)
}

func withSkippedCards(text string, skipped []string) string {
	if len(skipped) == 0 {
		return text
	}
	var builder strings.Builder
	builder.WriteString("The user wrote this instead of answering your open cards, which are now closed:\n")
	for _, card := range skipped {
		builder.WriteString("- " + card + "\n")
	}
	builder.WriteString("Read their message as the answer. A command that waited for approval did not run; run it again if they allowed it.\n\n")
	builder.WriteString(text)
	return builder.String()
}

func isAnswerableCard(kind store.ItemKind) bool {
	return kind == store.ItemApproval || kind == store.ItemQuestion || kind == store.ItemSignIn
}

func settleCard(payload *cardPayload, kind store.ItemKind, answer string) error {
	if kind == store.ItemSignIn {
		return settleSignIn(payload, answer)
	}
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

func settleSignIn(payload *cardPayload, answer string) error {
	switch answer {
	case signInDone:
		payload.State = api.CardDone
	case signInSkip:
		payload.State = api.CardSkipped
	default:
		return problem.New("Answer done or skip.")
	}
	return nil
}

func (service *Service) cardContinuation(ctx context.Context, card store.Item, payload cardPayload) continuation {
	return service.continuationWithNote(ctx, card.SessionID, payload.BotSessionID, cardAnswerNote(card.Text, payload))
}

func (service *Service) continuationWithNote(ctx context.Context, chatSessionID string, botSessionID string, note string) continuation {
	if chatSessionID != botSessionID {
		note += service.groupNote(ctx, chatSessionID, "card")
	}
	return continuation{trigger: TriggerCardAnswered, text: note}
}

func cardAnswerNote(text string, payload cardPayload) string {
	switch payload.State {
	case api.CardAllowed:
		return fmt.Sprintf("The user allowed: %s\nGo ahead with it.", text)
	case api.CardDenied:
		return fmt.Sprintf("The user denied: %s\nDo not do it. Continue without it, or tell the user what you need instead.", text)
	case api.CardDone:
		return fmt.Sprintf("The user says they finished: %s\nTry again what needed it.", text)
	case api.CardSkipped:
		return fmt.Sprintf("The user skipped: %s\nContinue without it, or tell the user what you need it for.", text)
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

func isPendingCard(item store.Item) bool {
	switch item.Kind {
	case store.ItemTakeover:
		return decodeTakeover(item.Payload).State == api.TakeoverPending
	case store.ItemApproval, store.ItemQuestion, store.ItemSignIn:
		return decodeCard(item.Payload).State == api.CardPending
	case store.ItemConnection:
		return decodeConnectionCard(item.Payload).State == api.ConnectionCardPending
	case store.ItemComputer:
		return decodeComputerCard(item.Payload).State == api.ComputerCardPending
	case store.ItemSecret:
		return decodeSecretCard(item.Payload).State == api.SecretCardPending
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
	card := &api.Card{State: decoded.State, Choices: choices, Answer: decoded.Answer, BotID: decoded.BotID, SignIn: decoded.SignIn, Proposal: decoded.Proposal}
	if decoded.ToolCall != nil {
		card.Tool = decoded.ToolCall.Tool
		card.Arguments = indentedArguments(decoded.ToolCall.Arguments)
		card.Icon = decoded.ToolCall.Icon
	}
	return card
}

func indentedArguments(arguments json.RawMessage) string {
	var indented bytes.Buffer
	if err := json.Indent(&indented, arguments, "", "  "); err != nil {
		return string(arguments)
	}
	return indented.String()
}
