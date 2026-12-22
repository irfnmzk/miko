package session

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	writtenAnswerNote = "The user wrote this instead of answering your card (%s), which is now closed:\n%s\nRead it as their answer. A command or tool call that waited on the card did not run; run it again if they allowed it."
	writtenFilesNote  = "The user sent a message with files instead of answering your card (%s), which is now closed. End your turn now without another message; their message comes next."
)

func (service *Service) answerHeldCardByWriting(ctx context.Context, record store.Session, text string, attachments []api.Attachment, viewerID string) (api.Item, bool, error) {
	if !service.hasHeldAnswerableCard(ctx, record.ID) {
		return service.queueWhileWaiting(ctx, record, text, attachments, viewerID)
	}
	message := service.newItem(record.ID, store.ItemMessage)
	message.Role = store.RoleUser
	message.Text = text
	message.Payload = encode(messagePayload{Attachments: attachments, MemberID: viewerID})
	if err := service.addItem(ctx, message); err != nil {
		return api.Item{}, true, err
	}
	prompt := service.senderPromptFor(ctx, record, text, viewerID)
	skipped := service.skipAnswerableCards(ctx, record.ID)
	next := continuation{trigger: TriggerUser, text: withSkippedCards(prompt, cardTexts(skipped)), startedBy: viewerID, attachments: attachments}
	queue := func() { service.continueWith(context.WithoutCancel(ctx), record.ID, next) }
	withFiles := len(attachments) > 0
	delivered := false
	for _, card := range skipped {
		held := heldAnswer{answer: CardAnswer{Note: writtenNote(card.Text, prompt, withFiles)}, fallback: queue}
		if withFiles {
			held.fallback = func() {}
		}
		if service.handToWaiter(card.ID, held) {
			delivered = true
		}
	}
	if !delivered || withFiles {
		queue()
	}
	service.publishSession(ctx, record.ID)
	return toAPIItem(message), true, nil
}

func (service *Service) queueWhileWaiting(ctx context.Context, record store.Session, text string, attachments []api.Attachment, viewerID string) (api.Item, bool, error) {
	if !service.IsWaitingOnCard(record.ID) {
		return api.Item{}, false, nil
	}
	item, err := service.queueUserMessage(ctx, record, text, attachments, viewerID)
	return item, true, err
}

func (service *Service) hasHeldAnswerableCard(ctx context.Context, chatSessionID string) bool {
	if !service.hasWaiters() {
		return false
	}
	for _, card := range service.answerableCards(ctx, chatSessionID) {
		if service.isWaitedOn(card.ID) {
			return true
		}
	}
	return false
}

func (service *Service) hasWaiters() bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	return len(service.waiters) > 0
}

func (service *Service) isWaitedOn(cardID string) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	_, found := service.waiters[cardID]
	return found
}

func writtenNote(cardText string, message string, withFiles bool) string {
	if withFiles {
		return fmt.Sprintf(writtenFilesNote, cardText)
	}
	return fmt.Sprintf(writtenAnswerNote, cardText, message)
}
