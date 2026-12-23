package session

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	stoppedNotice      = "Stopped."
	outOfCreditsNotice = "This account ran out of credits, so the chat moved to another account."
)

type turn struct {
	mutex            sync.Mutex
	sessionID        string
	startedBy        string
	harnessSessionID string
	cancelled        bool
	streaming        *store.Item
	toolCalls        map[string]*store.Item
	plan             *store.Item
	lastReply        *store.Item
	aside            bool
	replies          []store.Item
	askedApproval    bool
	waitingOnCard    atomic.Bool
	ended            chan struct{}
}

func (current *turn) takeApproval() bool {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.askedApproval {
		return false
	}
	current.askedApproval = true
	return true
}

func (current *turn) releaseApproval() {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.askedApproval = false
}

func (current *turn) setWaitingOnCard(waiting bool) {
	current.waitingOnCard.Store(waiting)
}

func (current *turn) isWaitingOnCard() bool {
	return current.waitingOnCard.Load()
}

func newTurn(sessionID string) *turn {
	return &turn{sessionID: sessionID, toolCalls: map[string]*store.Item{}, ended: make(chan struct{})}
}

func (current *turn) attach(harnessSessionID string) (cancelled bool) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.harnessSessionID = harnessSessionID
	return current.cancelled
}

func (current *turn) markCancelled() (harnessSessionID string) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.cancelled = true
	return current.harnessSessionID
}

func (current *turn) belongsTo(harnessSessionID string) bool {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.harnessSessionID == harnessSessionID
}

func (service *Service) runTurn(record store.Session, current *turn, message turnMessage, trigger string, userItemID string) {
	ctx := context.Background()
	current.aside = trigger == TriggerBotMessage
	service.hooks().BeforeTurn(ctx, record)
	stopReason, err := service.promptHarness(ctx, record, current, message, trigger, userItemID)
	if service.isClosing() {
		return
	}
	finished := service.finishTurn(ctx, current, stopReason, err)
	finished.Session = record
	finished.Trigger = trigger
	finished.StartedBy = current.startedBy
	service.endTurn(ctx, record.ID)
	service.hooks().AfterTurn(ctx, record)
	service.publishSession(ctx, record.ID)
	service.answerUntakenSteers(ctx, record, current, finished.Stopped)
	service.startQueuedContinuation(ctx, record.ID)
	service.notifyTurnFinished(ctx, finished)
}

func (service *Service) promptHarness(ctx context.Context, record store.Session, current *turn, message turnMessage, trigger string, userItemID string) (harness.StopReason, error) {
	prompt, err := service.promptFor(ctx, record, message)
	if err != nil {
		return "", err
	}
	notes := service.takeNotes(record.ID)
	stopReason, err := service.promptOnce(ctx, record, current, prompt, notes, trigger, userItemID)
	if !errors.Is(err, harness.ErrOutOfCredits) {
		return stopReason, err
	}
	service.moveToAnotherAccount(ctx, current)
	if latest, readErr := service.options.Store.Session(ctx, record.ID); readErr == nil {
		record = latest
	}
	return service.promptOnce(ctx, record, current, prompt, notes, trigger, userItemID)
}

func (service *Service) promptOnce(ctx context.Context, record store.Session, current *turn, prompt harness.Prompt, notes []string, trigger string, userItemID string) (harness.StopReason, error) {
	harnessSessionID, fresh, handoff, err := service.prepareHarnessSession(ctx, record, userItemID)
	if err != nil {
		return "", err
	}
	if cancelled := current.attach(harnessSessionID); cancelled {
		return harness.StopCancelled, nil
	}
	agent := service.sessionHarness(record)
	selection := harness.Selection{Model: record.Model, Options: decodeOptions(record.ModelOptions)}
	if err := agent.Configure(ctx, harnessSessionID, selection); err != nil {
		return "", err
	}
	fresh = fresh || service.takeCompacted(harnessSessionID)
	turnContext := Turn{Session: record, Fresh: fresh, Handoff: handoff, Trigger: trigger, Notes: notes}
	prompt = service.hooks().PreparePrompt(ctx, turnContext, prompt)
	return agent.Prompt(ctx, harnessSessionID, prompt)
}

func (service *Service) moveToAnotherAccount(ctx context.Context, current *turn) {
	current.mutex.Lock()
	service.closeStreaming(ctx, current)
	current.mutex.Unlock()
	service.addNotice(ctx, current.sessionID, store.ItemNotice, outOfCreditsNotice)
}

func (service *Service) HandleHarnessEvent(event harness.Event) {
	if service.handleSideEvent(event) {
		return
	}
	if service.handleContextEvent(event) {
		return
	}
	current := service.turnFor(event.HarnessSessionID)
	if current == nil {
		return
	}
	ctx := context.Background()
	current.mutex.Lock()
	defer current.mutex.Unlock()
	switch event.Kind {
	case harness.EventTextDelta:
		service.streamText(ctx, current, store.ItemMessage, event.Text)
	case harness.EventThoughtDelta:
		service.streamText(ctx, current, store.ItemThought, event.Text)
	case harness.EventToolCall:
		if event.ToolCall != nil {
			service.recordToolCall(ctx, current, *event.ToolCall)
		}
	case harness.EventPlan:
		service.recordPlan(ctx, current, event.Plan)
	case harness.EventNotice:
		service.closeStreaming(ctx, current)
		service.addNotice(ctx, current.sessionID, store.ItemNotice, event.Text)
	}
}

func (service *Service) streamText(ctx context.Context, current *turn, kind store.ItemKind, text string) {
	if text == "" {
		return
	}
	if current.streaming != nil && current.streaming.Kind == kind {
		current.streaming.Text += text
		service.publishDelta(current.sessionID, current.streaming.ID, text)
		return
	}
	service.closeStreaming(ctx, current)
	item := service.newItem(current.sessionID, kind)
	if kind == store.ItemMessage {
		item.Role = store.RoleAssistant
		if current.aside {
			item.Payload = encode(messagePayload{Aside: true})
		}
	}
	item.Text = text
	if service.addItem(ctx, item) == nil {
		current.streaming = &item
	}
}

func (service *Service) closeStreaming(ctx context.Context, current *turn) {
	if current.streaming == nil {
		return
	}
	current.streaming.UpdatedAt = service.options.Now()
	service.updateItem(ctx, *current.streaming)
	if current.streaming.Kind == store.ItemMessage {
		reply := *current.streaming
		current.lastReply = &reply
		current.replies = append(current.replies, reply)
	}
	current.streaming = nil
}

func (service *Service) recordToolCall(ctx context.Context, current *turn, update harness.ToolCall) {
	update = service.withShownPaths(ctx, current.sessionID, update)
	existing := current.toolCalls[update.ID]
	if existing == nil {
		service.closeStreaming(ctx, current)
		item := service.newItem(current.sessionID, store.ItemToolCall)
		item.Payload = encode(mergeToolCall(newToolCall(update.ID), update))
		if service.addItem(ctx, item) == nil {
			current.toolCalls[update.ID] = &item
		}
		return
	}
	existing.Payload = encode(mergeToolCall(decodeToolCall(existing.Payload), update))
	existing.UpdatedAt = service.options.Now()
	service.updateItem(ctx, *existing)
}

func (service *Service) withShownPaths(ctx context.Context, sessionID string, update harness.ToolCall) harness.ToolCall {
	if len(update.Diffs) == 0 && len(update.Locations) == 0 {
		return update
	}
	hooks := service.hooks()
	diffs := make([]harness.Diff, len(update.Diffs))
	for index, diff := range update.Diffs {
		diff.Path = hooks.ShowPath(ctx, sessionID, diff.Path)
		diffs[index] = diff
	}
	locations := make([]string, len(update.Locations))
	for index, location := range update.Locations {
		locations[index] = hooks.ShowPath(ctx, sessionID, location)
	}
	update.Diffs = diffs
	update.Locations = locations
	return update
}

func (service *Service) recordPlan(ctx context.Context, current *turn, entries []harness.PlanEntry) {
	payload := encode(toAPIPlan(entries))
	if current.plan == nil {
		service.closeStreaming(ctx, current)
		item := service.newItem(current.sessionID, store.ItemPlan)
		item.Payload = payload
		if service.addItem(ctx, item) == nil {
			current.plan = &item
		}
		return
	}
	current.plan.Payload = payload
	current.plan.UpdatedAt = service.options.Now()
	service.updateItem(ctx, *current.plan)
}

func (service *Service) finishTurn(ctx context.Context, current *turn, stopReason harness.StopReason, err error) FinishedTurn {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	service.closeStreaming(ctx, current)
	stopped := current.cancelled || stopReason == harness.StopCancelled
	defer service.reportNotices(ctx, current, stopped, stopReason, err)
	service.keepPagesOf(current.sessionID, current.replies)
	return FinishedTurn{LastReply: current.lastReply, Replies: current.replies, Stopped: stopped, Failed: err != nil}
}

func (service *Service) reportNotices(ctx context.Context, current *turn, stopped bool, stopReason harness.StopReason, err error) {
	if stopped || err != nil {
		for _, item := range current.toolCalls {
			service.failUnfinishedToolCall(ctx, *item)
		}
	}
	switch {
	case stopped:
		service.addNotice(ctx, current.sessionID, store.ItemNotice, stoppedNotice)
	case err != nil:
		service.addNotice(ctx, current.sessionID, store.ItemError, err.Error())
	case stopReason != "" && stopReason != harness.StopEndTurn:
		service.addNotice(ctx, current.sessionID, store.ItemNotice, "Turn ended early: "+string(stopReason))
	}
}

func (service *Service) addNotice(ctx context.Context, sessionID string, kind store.ItemKind, text string) {
	notice := service.newItem(sessionID, kind)
	notice.Text = text
	service.addItem(ctx, notice)
}
