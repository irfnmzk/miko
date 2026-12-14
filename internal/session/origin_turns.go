package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerGroup      = "group message"
	originLabelLength = 160
)

type Origin struct {
	GroupID   string
	GroupName string
	Request   string
}

func (origin Origin) IsGroup() bool {
	return origin.GroupID != ""
}

type FinishedTurn struct {
	Session   store.Session
	Origin    Origin
	LastReply *store.Item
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

func (service *Service) StartOriginTurn(ctx context.Context, sessionID string, origin Origin, attachments []api.Attachment) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	current, err := service.beginTurn(ctx, sessionID)
	if err != nil {
		return err
	}
	marker := service.newItem(sessionID, store.ItemOrigin)
	current.origin = origin
	marker.Text = shorten(origin.Request, originLabelLength)
	marker.Payload = encode(api.TurnOrigin{GroupID: origin.GroupID, GroupName: origin.GroupName})
	if err := service.addItem(ctx, marker); err != nil {
		service.endTurn(ctx, sessionID)
		return err
	}
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, turnMessage{Attachments: attachments}, TriggerGroup, "")
	return nil
}

func (service *Service) RunningOrigin(sessionID string) Origin {
	service.turns.Lock()
	current := service.running[sessionID]
	service.turns.Unlock()
	if current == nil {
		return Origin{}
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.origin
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
	if len(attachments) > 0 {
		message.Payload = encode(messagePayload{Attachments: attachments})
	}
	if err := service.addItem(ctx, message); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, sessionID)
	return message, nil
}

func (service *Service) PostBotMessage(ctx context.Context, sessionID string, botID string, text string, files []string) (store.Item, error) {
	message := service.newItem(sessionID, store.ItemMessage)
	message.Role = store.RoleAssistant
	message.Text = strings.TrimSpace(text)
	message.Payload = encode(messagePayload{BotID: botID, Files: files})
	if err := service.addItem(ctx, message); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, sessionID)
	return message, nil
}

func (service *Service) AddHandoff(ctx context.Context, sessionID string, handoff api.Handoff, text string) (store.Item, error) {
	record := service.newItem(sessionID, store.ItemHandoff)
	record.Text = strings.TrimSpace(text)
	record.Payload = encode(handoff)
	if err := service.addItem(ctx, record); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, sessionID)
	return record, nil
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
