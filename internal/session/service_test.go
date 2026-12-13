package session

import (
	"context"
	"errors"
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
	promptErr   error
	release     chan struct{}
	newSessions int
	resumed     []string
}

func (fake *fakeHarness) NewSession(ctx context.Context, cwd string) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.newSessions++
	return "harness-session", nil
}

func (fake *fakeHarness) ResumeSession(ctx context.Context, harnessSessionID string, cwd string) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.resumed = append(fake.resumed, harnessSessionID)
	return nil
}

func (fake *fakeHarness) Prompt(ctx context.Context, harnessSessionID string, text string) error {
	if fake.release != nil {
		<-fake.release
	}
	for _, piece := range fake.reply {
		fake.listener(harness.Event{HarnessSessionID: harnessSessionID, Kind: harness.EventTextDelta, Text: piece})
	}
	return fake.promptErr
}

func (fake *fakeHarness) Cancel(harnessSessionID string) error { return nil }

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
	service := NewService(Options{Store: database, Harness: fake, Publisher: events, ScratchRoot: filepath.Join(directory, "scratch"), WorktreesRoot: filepath.Join(directory, "worktrees")})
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

func assistantReplyIsSaved(t *testing.T, test fixture, sessionID string) string {
	t.Helper()
	var reply string
	waitUntil(t, func() bool {
		messages, _ := test.service.Messages(context.Background(), sessionID)
		for _, message := range messages {
			if message.Role == string(store.RoleAssistant) {
				reply = message.Text
				return true
			}
		}
		return false
	})
	return reply
}

func TestAScratchSessionGetsItsOwnFolder(t *testing.T) {
	test := newFixture(t, &fakeHarness{})

	created, err := test.service.CreateSession(context.Background(), api.CreateSessionRequest{Location: LocationScratch})

	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Location != LocationScratch || !strings.HasSuffix(created.Cwd, created.ID) {
		t.Fatalf("unexpected session %+v", created)
	}
}

func TestSendingAMessageSavesTheStreamedReply(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"Hel", "lo"}})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	if _, err := test.service.SendMessage(ctx, created.ID, "say hello"); err != nil {
		t.Fatalf("send: %v", err)
	}

	if reply := assistantReplyIsSaved(t, test, created.ID); reply != "Hello" {
		t.Fatalf("expected Hello, got %q", reply)
	}
	if !test.events.has(func(event api.Event) bool { return event.Type == api.EventMessageDelta && event.Text == "lo" }) {
		t.Fatal("expected streamed deltas to be published")
	}
}

func TestTheFirstMessageBecomesTheTitle(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	test.service.SendMessage(ctx, created.ID, "Fix the login bug\nmore detail here")
	assistantReplyIsSaved(t, test, created.ID)

	sessions, _ := test.service.Sessions(ctx)
	if sessions[0].Title != "Fix the login bug" {
		t.Fatalf("unexpected title %q", sessions[0].Title)
	}
}

func TestASecondMessageWaitsForTheRunningTurn(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, release: make(chan struct{})}
	test := newFixture(t, fake)
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	test.service.SendMessage(ctx, created.ID, "first")

	_, err := test.service.SendMessage(ctx, created.ID, "second")
	close(fake.release)

	if !errors.Is(err, ErrTurnRunning) {
		t.Fatalf("expected ErrTurnRunning, got %v", err)
	}
	assistantReplyIsSaved(t, test, created.ID)
}

func TestALaterTurnResumesTheSameHarnessSession(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	test.service.SendMessage(ctx, created.ID, "first")
	assistantReplyIsSaved(t, test, created.ID)
	waitUntil(t, func() bool { sessions, _ := test.service.Sessions(ctx); return !sessions[0].Running })

	test.service.SendMessage(ctx, created.ID, "second")
	waitUntil(t, func() bool {
		test.harness.mutex.Lock()
		defer test.harness.mutex.Unlock()
		return len(test.harness.resumed) == 1
	})

	if test.harness.newSessions != 1 || test.harness.resumed[0] != "harness-session" {
		t.Fatalf("expected one new session then a resume, got %d and %v", test.harness.newSessions, test.harness.resumed)
	}
}

func TestAFailedPromptIsReported(t *testing.T) {
	test := newFixture(t, &fakeHarness{promptErr: errors.New("kiro crashed")})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	test.service.SendMessage(ctx, created.ID, "hi")

	waitUntil(t, func() bool {
		return test.events.has(func(event api.Event) bool {
			return event.Type == api.EventTurnFailed && strings.Contains(event.Error, "kiro crashed")
		})
	})
}

func TestEmptyMessagesAreRefused(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	created, _ := test.service.CreateSession(context.Background(), api.CreateSessionRequest{Location: LocationScratch})

	_, err := test.service.SendMessage(context.Background(), created.ID, "   ")

	if !errors.Is(err, ErrEmptyText) {
		t.Fatalf("expected ErrEmptyText, got %v", err)
	}
}
