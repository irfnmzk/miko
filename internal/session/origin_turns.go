package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

type FinishedTurn struct {
	Session   store.Session
	StartedBy string
	Trigger   string
	LastReply *store.Item
	Replies   []store.Item
	Stopped   bool
	Failed    bool
}

type TurnListener func(ctx context.Context, finished FinishedTurn)

func (service *Service) SetTurnListener(listener TurnListener) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.turnListener = listener
}

func (service *Service) notifyTurnFinished(ctx context.Context, finished FinishedTurn) {
	service.turns.Lock()
	listener := service.turnListener
	service.turns.Unlock()
	if listener != nil {
		listener(ctx, finished)
	}
}

func (service *Service) AddUserMessage(ctx context.Context, sessionID string, request api.SendMessageRequest) (store.Item, error) {
	text := strings.TrimSpace(request.Text)
	if text == "" && len(request.AttachmentIDs) == 0 {
		return store.Item{}, ErrEmptyText
	}
	attachments, err := service.uploadedAttachments(request.AttachmentIDs)
	if err != nil {
		return store.Item{}, err
	}
	message := service.newItem(sessionID, store.ItemMessage)
	message.Role = store.RoleUser
	message.Text = text
	message.Payload = encode(messagePayload{Attachments: attachments, MemberID: member.CurrentID(ctx)})
	if err := service.addItem(ctx, message); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, sessionID)
	return message, nil
}

func (service *Service) PostBotMessage(ctx context.Context, sessionID string, botID string, text string, files []string) (store.Item, error) {
	attachments, err := service.attachBotFiles(ctx, sessionID, botID, files)
	if err != nil {
		return store.Item{}, err
	}
	message := service.newItem(sessionID, store.ItemMessage)
	message.Role = store.RoleAssistant
	message.Text = strings.TrimSpace(text)
	message.Payload = encode(messagePayload{BotID: botID, Attachments: attachments})
	if err := service.addItem(ctx, message); err != nil {
		return store.Item{}, err
	}
	service.keepPagesOf(sessionID, []store.Item{message})
	service.publishSession(ctx, sessionID)
	return message, nil
}

func (service *Service) ReplaceWithNotice(ctx context.Context, record store.Item, text string) error {
	record.Kind = store.ItemNotice
	record.Role = ""
	record.Text = text
	record.Payload = ""
	record.UpdatedAt = service.options.Now()
	return service.updateItem(ctx, record)
}

func shorten(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}
