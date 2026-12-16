package group

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type delivery struct {
	id            string
	groupID       string
	reason        reason
	triggerItemID string
	fromBotID     string
	request       string
	attachments   []api.Attachment
	startedBy     string
}

type activeDelivery struct {
	delivery
	posted bool
	shown  []string
}

type messageFields struct {
	Attachments []api.Attachment `json:"attachments"`
	BotID       string           `json:"botId"`
	MemberID    string           `json:"memberId"`
}

func decodeMessage(item store.Item) messageFields {
	var fields messageFields
	json.Unmarshal([]byte(item.Payload), &fields)
	return fields
}

func (service *Service) SendMessage(ctx context.Context, groupID string, request api.SendMessageRequest) (api.Item, error) {
	record, err := service.groupOfViewer(ctx, groupID)
	if err != nil {
		return api.Item{}, err
	}
	earlier, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return api.Item{}, err
	}
	message, err := service.options.Sessions.AddUserMessage(ctx, record.SessionID, request)
	if err != nil {
		return api.Item{}, err
	}
	members := service.liveMembers(ctx, record)
	attachments := decodeMessage(message).Attachments
	for _, target := range route(message.Text, members, lastSpeakerOf(earlier)) {
		service.enqueue(target.bot.ID, delivery{
			groupID:       groupID,
			reason:        target.reason,
			triggerItemID: message.ID,
			request:       message.Text,
			attachments:   attachments,
			startedBy:     member.CurrentID(ctx),
		})
	}
	for _, member := range members {
		service.pump(ctx, member.ID)
	}
	service.publish(ctx, groupID)
	return session.APIItem(message), nil
}

func lastSpeakerOf(items []store.Item) string {
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		if item.Kind != store.ItemMessage || item.Role != store.RoleAssistant {
			continue
		}
		if botID := decodeMessage(item).BotID; botID != "" {
			return botID
		}
	}
	return ""
}

func (service *Service) enqueue(botID string, next delivery) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	next.id = newID()
	service.queues[botID] = append(service.queues[botID], next)
}

func (service *Service) waitingIn(groupID string) []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	waiting := []string{}
	for botID, queue := range service.queues {
		for _, queued := range queue {
			if queued.groupID == groupID {
				waiting = append(waiting, botID)
				break
			}
		}
	}
	sort.Strings(waiting)
	return waiting
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	botID := finished.Session.BotID
	if botID == "" {
		return
	}
	if finished.Origin.IsGroup() {
		service.dropAnswered(ctx, botID, finished)
		service.completeDelivery(ctx, botID, finished)
		service.botChanged(ctx, finished.Session.ID)
	}
	service.pump(ctx, botID)
}

func (service *Service) pump(ctx context.Context, botID string) {
	for {
		next, found := service.nextDelivery(botID)
		if !found {
			return
		}
		started, keep := service.start(ctx, botID, next)
		if started || keep {
			return
		}
		service.removeDelivery(botID, next.id)
	}
}

func (service *Service) nextDelivery(botID string) (delivery, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.active[botID] != nil || len(service.queues[botID]) == 0 {
		return delivery{}, false
	}
	return service.queues[botID][0], true
}

func (service *Service) start(ctx context.Context, botID string, next delivery) (started bool, keep bool) {
	record, err := service.options.Store.Group(ctx, next.groupID)
	if err != nil || !record.HasMember(botID) {
		return false, false
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil || !bot.ArchivedAt.IsZero() {
		return false, false
	}
	service.setActive(botID, &activeDelivery{delivery: next})
	origin := session.Origin{GroupID: record.ID, GroupName: record.Name, Request: service.requestLabel(ctx, next), StartedBy: next.startedBy}
	err = service.options.Sessions.StartOriginTurn(ctx, bot.SessionID, origin, next.attachments)
	if err == nil {
		service.removeDelivery(botID, next.id)
		service.publish(ctx, record.ID)
		return true, true
	}
	service.setActive(botID, nil)
	if message, isProblem := problem.Message(err); isProblem {
		service.options.Sessions.AddNotice(ctx, record.SessionID, bot.Name+" did not answer: "+message)
	}
	return false, errors.Is(err, session.ErrTurnRunning)
}

func (service *Service) requestLabel(ctx context.Context, next delivery) string {
	if next.reason != reasonBotMention {
		return next.request
	}
	return service.botName(ctx, next.fromBotID) + ": " + next.request
}

func (service *Service) setActive(botID string, current *activeDelivery) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if current == nil {
		delete(service.active, botID)
		return
	}
	service.active[botID] = current
}

func (service *Service) activeOf(botID string) (activeDelivery, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	current := service.active[botID]
	if current == nil {
		return activeDelivery{}, false
	}
	return *current, true
}

func (service *Service) markActive(botID string, groupID string, update func(*activeDelivery)) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	current := service.active[botID]
	if current != nil && current.groupID == groupID {
		update(current)
	}
}

func (service *Service) removeDelivery(botID string, id string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	queue := service.queues[botID]
	for index, queued := range queue {
		if queued.id == id {
			service.queues[botID] = append(queue[:index:index], queue[index+1:]...)
			return
		}
	}
}

func (service *Service) dropDeliveriesOf(groupID string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	for botID, queue := range service.queues {
		kept := []delivery{}
		for _, queued := range queue {
			if queued.groupID != groupID {
				kept = append(kept, queued)
			}
		}
		service.queues[botID] = kept
	}
}

func (service *Service) completeDelivery(ctx context.Context, botID string, finished session.FinishedTurn) {
	defer service.setActive(botID, nil)
	current, found := service.activeOf(botID)
	if !found {
		return
	}
	record, err := service.options.Store.Group(ctx, current.groupID)
	if err != nil {
		return
	}
	reply := finished.LastReply
	if reply == nil || strings.TrimSpace(reply.Text) == "" || finished.Stopped {
		return
	}
	if current.posted {
		service.options.Sessions.ReplaceWithNotice(ctx, *reply, "Replied in "+record.Name+".")
		return
	}
	message, err := service.options.Sessions.PostBotMessage(ctx, record.SessionID, botID, reply.Text, nil)
	if err != nil {
		return
	}
	service.wakeMentioned(ctx, record, botID, message, finished.StartedBy)
	service.publish(ctx, record.ID)
	service.options.Sessions.ReplaceWithNotice(ctx, *reply, "Replied in "+record.Name+".")
}

func (service *Service) WorkingIn(botID string) string {
	current, found := service.activeOf(botID)
	if !found {
		return ""
	}
	return current.groupID
}

func (service *Service) botChanged(ctx context.Context, sessionID string) {
	if service.options.BotChanged != nil {
		service.options.BotChanged(ctx, sessionID)
	}
}
