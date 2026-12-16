package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerBotMessage = "a message from another bot"
	TriggerBotReply   = "another bot answered your message"
)

func (service *Service) AddBotMessageRow(ctx context.Context, sessionID string, row api.BotMessage, text string) error {
	marker := service.botMessageRow(sessionID, row, text)
	if err := service.addItem(ctx, marker); err != nil {
		return err
	}
	service.publishSession(ctx, sessionID)
	return nil
}

func (service *Service) StartBotMessageTurn(ctx context.Context, sessionID string, row api.BotMessage, text string, trigger string, prompt string, startedBy string) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	current, err := service.beginTurn(ctx, sessionID, startedBy)
	if err != nil {
		return err
	}
	marker := service.botMessageRow(sessionID, row, text)
	if err := service.addItem(ctx, marker); err != nil {
		service.endTurn(ctx, sessionID)
		return err
	}
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, turnMessage{Text: prompt}, trigger, "")
	return nil
}

func (service *Service) botMessageRow(sessionID string, row api.BotMessage, text string) store.Item {
	marker := service.newItem(sessionID, store.ItemBotMessage)
	marker.Text = strings.TrimSpace(text)
	marker.Payload = encode(row)
	return marker
}

func (service *Service) ShowAsBotMessage(ctx context.Context, record store.Item, row api.BotMessage) error {
	record.Kind = store.ItemBotMessage
	record.Role = ""
	record.Payload = encode(row)
	record.UpdatedAt = service.options.Now()
	if err := service.updateItem(ctx, record); err != nil {
		return err
	}
	service.publishSession(ctx, record.SessionID)
	return nil
}

func (service *Service) HideAsActivity(ctx context.Context, sessionID string, records []store.Item) error {
	for _, record := range records {
		record.Kind = store.ItemThought
		record.Role = ""
		record.UpdatedAt = service.options.Now()
		if err := service.updateItem(ctx, record); err != nil {
			return err
		}
	}
	service.publishSession(ctx, sessionID)
	return nil
}
