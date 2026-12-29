package session

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type fakeHarness struct {
	mutex       sync.Mutex
	listener    harness.Listener
	reply       []string
	events      []harness.Event
	promptErr   error
	release     chan struct{}
	newSessions int
	resumed     []string
	cancelled   []string
	selections  []harness.Selection
	commands    []string
	prompts     []harness.Prompt
	commandGate chan struct{}
	owners      []string
	creditsOut  bool
	accountOut  bool
	id          string
	steerable   bool
	takesSteers bool
	steers      []string
	untaken     []string
}

func (fake *fakeHarness) CanSteer() bool {
	return fake.steerable
}

func (fake *fakeHarness) Steer(ctx context.Context, harnessSessionID string, text string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.steers = append(fake.steers, text)
	if !fake.takesSteers {
		fake.untaken = append(fake.untaken, text)
	}
	return nil
}

func (fake *fakeHarness) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	untaken := fake.untaken
	fake.untaken = nil
	return untaken
}

func (fake *fakeHarness) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.newSessions++
	fake.owners = append(fake.owners, setup.Owner)
	fake.accountOut = false
	if fake.newSessions == 1 {
		return "harness-session", nil
	}
	return fmt.Sprintf("harness-session-%d", fake.newSessions), nil
}

func (fake *fakeHarness) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.resumed = append(fake.resumed, harnessSessionID)
	if fake.accountOut {
		return errors.New("account out of credits")
	}
	return nil
}

func (fake *fakeHarness) ID() string {
	if fake.id == "" {
		return "kiro"
	}
	return fake.id
}
func (fake *fakeHarness) CostUnit() string { return harness.UnitCredits }

func (fake *fakeHarness) Catalog(ctx context.Context) harness.Catalog {
	return harness.Catalog{
		ID:            fake.ID(),
		Name:          strings.ToUpper(fake.ID()[:1]) + fake.ID()[1:],
		Available:     true,
		Models:        []harness.Model{{ID: "default", Name: "Auto", IsDefault: true}},
		SlashCommands: []harness.SlashCommand{{Name: "compact", Description: "Summarize the conversation"}},
	}
}

func (fake *fakeHarness) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.selections = append(fake.selections, selection)
	return nil
}

func (fake *fakeHarness) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	fake.mutex.Lock()
	fake.commands = append(fake.commands, command)
	gate := fake.commandGate
	fake.mutex.Unlock()
	if gate != nil {
		<-gate
	}
	return nil
}

func (fake *fakeHarness) commandCount() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.commands)
}

func (fake *fakeHarness) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	fake.mutex.Lock()
	fake.prompts = append(fake.prompts, prompt)
	if fake.creditsOut {
		fake.creditsOut = false
		fake.accountOut = true
		fake.mutex.Unlock()
		return "", fmt.Errorf("kiro prompt: %w", harness.ErrOutOfCredits)
	}
	fake.mutex.Unlock()
	for _, event := range fake.events {
		event.HarnessSessionID = harnessSessionID
		fake.listener(event)
	}
	fake.mutex.Lock()
	release := fake.release
	fake.mutex.Unlock()
	if release != nil {
		<-release
	}
	if fake.wasCancelled() {
		return harness.StopCancelled, nil
	}
	for _, piece := range fake.reply {
		fake.listener(harness.Event{HarnessSessionID: harnessSessionID, Kind: harness.EventTextDelta, Text: piece})
	}
	return harness.StopEndTurn, fake.promptErr
}

func (fake *fakeHarness) Cancel(harnessSessionID string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.cancelled = append(fake.cancelled, harnessSessionID)
	if fake.release != nil {
		close(fake.release)
		fake.release = nil
	}
	return nil
}

func (fake *fakeHarness) wasCancelled() bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.cancelled) > 0
}

func (fake *fakeHarness) Close(ctx context.Context) error { return nil }

type eventLog struct {
	mutex  sync.Mutex
	events []api.Event
}

func (log *eventLog) Publish(event api.Event) {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	log.events = append(log.events, event)
}

func (log *eventLog) has(match func(api.Event) bool) bool {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	for _, event := range log.events {
		if match(event) {
			return true
		}
	}
	return false
}

type fixture struct {
	service *Service
	harness *fakeHarness
	events  *eventLog
	store   *store.Store
}

func newFixture(t *testing.T, fake *fakeHarness) fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	events := &eventLog{}
	service := NewService(Options{Store: database, Harnesses: []harness.Harness{fake}, AttachmentsRoot: filepath.Join(directory, "attachments"), Publisher: events})
	fake.listener = service.HandleHarnessEvent
	return fixture{service: service, harness: fake, events: events, store: database}
}

func waitUntil(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func turnFinishes(t *testing.T, test fixture, sessionID string) []api.Item {
	t.Helper()
	waitUntil(t, func() bool { return !test.service.isRunning(sessionID) })
	items, err := test.service.Items(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	return items
}

func assistantReplyIsSaved(t *testing.T, test fixture, sessionID string) string {
	t.Helper()
	for _, item := range turnFinishes(t, test, sessionID) {
		if item.Kind == api.ItemMessage && item.Role == string(store.RoleAssistant) {
			return item.Text
		}
	}
	t.Fatal("no assistant reply was saved")
	return ""
}

func itemsOfKind(items []api.Item, kind api.ItemKind) []api.Item {
	var matching []api.Item
	for _, item := range items {
		if item.Kind == kind {
			matching = append(matching, item)
		}
	}
	return matching
}

func TestSendingAMessageSavesTheStreamedReply(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"Hel", "lo"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})

	if _, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "say hello"}); err != nil {
		t.Fatalf("send: %v", err)
	}

	if reply := assistantReplyIsSaved(t, test, created.ID); reply != "Hello" {
		t.Fatalf("expected Hello, got %q", reply)
	}
	if !test.events.has(func(event api.Event) bool { return event.Type == api.EventItemDelta && event.Text == "lo" }) {
		t.Fatal("expected streamed deltas to be published")
	}
}

func TestASecondMessageWaitsForTheRunningTurn(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, release: make(chan struct{})}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "first"})

	_, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "second"})
	test.service.Cancel(ctx, created.ID)

	if !errors.Is(err, ErrTurnRunning) {
		t.Fatalf("expected ErrTurnRunning, got %v", err)
	}
	turnFinishes(t, test, created.ID)
}

func TestALaterTurnResumesTheSameHarnessSession(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "first"})
	assistantReplyIsSaved(t, test, created.ID)
	waitUntil(t, func() bool { return !test.service.IsRunning(created.ID) })

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "second"})
	waitUntil(t, func() bool {
		test.harness.mutex.Lock()
		defer test.harness.mutex.Unlock()
		return len(test.harness.resumed) == 1
	})

	if test.harness.newSessions != 1 || test.harness.resumed[0] != "harness-session" {
		t.Fatalf("expected one new session then a resume, got %d and %v", test.harness.newSessions, test.harness.resumed)
	}
}

func TestAProviderFailureProducesOneErrorItem(t *testing.T) {
	failure := "endpoint answered 400: Missing session ID. Send a CommandCode-Session-Id header with one stable value per conversation. See https://commandcode.ai/docs/provider#session-id"
	test := newFixture(t, &fakeHarness{promptErr: errors.New(failure)})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "hi"})

	errors := itemsOfKind(turnFinishes(t, test, created.ID), api.ItemError)
	if len(errors) != 1 || errors[0].Text != failure {
		t.Fatalf("expected one unchanged provider error item, got %+v", errors)
	}
}

func TestATurnThatRunsOutOfCreditsMovesToAnotherAccount(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}, creditsOut: true})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "hi"})

	items := turnFinishes(t, test, created.ID)
	notices := itemsOfKind(items, api.ItemNotice)
	if len(notices) != 1 || notices[0].Text != outOfCreditsNotice {
		t.Fatalf("expected one notice about the move, got %+v", notices)
	}
	if failures := itemsOfKind(items, api.ItemError); len(failures) != 0 {
		t.Fatalf("expected no error, got %+v", failures)
	}
	if reply := assistantReplyIsSaved(t, test, created.ID); reply != "ok" || test.harness.newSessions != 2 {
		t.Fatalf("expected the reply from a second session, got %q after %d sessions", reply, test.harness.newSessions)
	}
}

func TestTheHarnessIsToldWhoOwnsTheSession(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "hi"})
	turnFinishes(t, test, created.ID)

	if len(test.harness.owners) != 1 || test.harness.owners[0] != created.ID {
		t.Fatalf("expected the chat to own its session, got %v", test.harness.owners)
	}
}

func TestEmptyMessagesAreRefused(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	created := newChat(t, test, api.SelectionRequest{})

	_, err := test.service.SendMessage(context.Background(), created.ID, api.SendMessageRequest{Text: "   "})

	if !errors.Is(err, ErrEmptyText) {
		t.Fatalf("expected ErrEmptyText, got %v", err)
	}
}

func TestToolCallsBecomeItemsBetweenTheText(t *testing.T) {
	fake := &fakeHarness{
		events: []harness.Event{
			{Kind: harness.EventThoughtDelta, Text: "plan it"},
			{Kind: harness.EventTextDelta, Text: "Writing it."},
			{Kind: harness.EventToolCall, ToolCall: &harness.ToolCall{ID: "call", Title: "Write File", Kind: "edit", Status: "in_progress"}},
			{Kind: harness.EventToolCall, ToolCall: &harness.ToolCall{ID: "call", Status: "completed", Diffs: []harness.Diff{{Path: "/a.txt", NewText: "hi"}}}},
			{Kind: harness.EventPlan, Plan: []harness.PlanEntry{{Content: "write", Status: "completed"}}},
		},
		reply: []string{"Done."},
	}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "write a.txt"})
	items := turnFinishes(t, test, created.ID)

	var kinds []string
	for _, item := range items {
		kinds = append(kinds, string(item.Kind))
	}
	if strings.Join(kinds, ",") != "message,thought,message,tool_call,plan,message" {
		t.Fatalf("unexpected item order %v", kinds)
	}
	toolCall := items[3].ToolCall
	if toolCall.Title != "Write File" || toolCall.Status != "completed" || len(toolCall.Diffs) != 1 {
		t.Fatalf("expected the update merged into the tool call, got %+v", toolCall)
	}
	if items[2].Text != "Writing it." || items[5].Text != "Done." {
		t.Fatalf("unexpected text items %q and %q", items[2].Text, items[5].Text)
	}
}

func TestStoppingATurnFailsItsOpenToolCalls(t *testing.T) {
	fake := &fakeHarness{
		events:  []harness.Event{{Kind: harness.EventToolCall, ToolCall: &harness.ToolCall{ID: "call", Title: "Run Command", Status: "in_progress"}}},
		release: make(chan struct{}),
	}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "run something long"})
	waitUntil(t, func() bool {
		items, _ := test.service.Items(ctx, created.ID)
		return len(itemsOfKind(items, api.ItemToolCall)) == 1
	})

	if err := test.service.Cancel(ctx, created.ID); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	items := turnFinishes(t, test, created.ID)

	if itemsOfKind(items, api.ItemToolCall)[0].ToolCall.Status != "failed" {
		t.Fatal("expected the open tool call to be marked failed")
	}
	notices := itemsOfKind(items, api.ItemNotice)
	if len(notices) != 1 || notices[0].Text != stoppedNotice {
		t.Fatalf("expected a stopped notice, got %+v", notices)
	}
}

func TestATurnCutShortByARestartIsMarkedInterrupted(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	moment := time.Now()
	test.store.AddItem(ctx, store.Item{ID: "call", SessionID: created.ID, Kind: store.ItemToolCall, Payload: `{"id":"call","status":"in_progress"}`, CreatedAt: moment, UpdatedAt: moment})
	test.store.SetTurnRunning(ctx, created.ID, true)

	if err := test.service.RecoverInterruptedTurns(ctx); err != nil {
		t.Fatalf("recover: %v", err)
	}

	items, _ := test.service.Items(ctx, created.ID)
	if items[0].ToolCall.Status != "failed" || items[1].Kind != api.ItemNotice || items[1].Text != interruptedNotice {
		t.Fatalf("unexpected items after recovery %+v", items)
	}
	running, _ := test.store.SessionsWithRunningTurns(ctx)
	if len(running) != 0 {
		t.Fatalf("expected no running turns left, got %v", running)
	}
}

func TestTurnsRunningAtShutdownAreLeftForRecovery(t *testing.T) {
	fake := &fakeHarness{release: make(chan struct{})}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "long task"})

	test.service.Close()
	fake.mutex.Lock()
	close(fake.release)
	fake.release = nil
	fake.mutex.Unlock()

	waitUntil(t, func() bool {
		running, _ := test.store.SessionsWithRunningTurns(ctx)
		items, _ := test.service.Items(ctx, created.ID)
		return len(running) == 1 && len(items) == 1
	})
}

func TestRunningTurnsCountsOnlyTurnsStillWorking(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, release: make(chan struct{})}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "work"})

	runningWhileWorking := test.service.RunningTurns()
	test.service.Cancel(ctx, created.ID)
	turnFinishes(t, test, created.ID)

	if runningWhileWorking != 1 {
		t.Fatalf("expected 1 running turn while working, got %d", runningWhileWorking)
	}
	if test.service.RunningTurns() != 0 {
		t.Fatalf("expected no running turns after the turn ended, got %d", test.service.RunningTurns())
	}
}
