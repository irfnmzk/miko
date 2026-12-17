package routine

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type fakeHarness struct {
	mutex    sync.Mutex
	listener harness.Listener
	reply    string
	release  chan struct{}
	prompts  []string
	sessions int
}

func (fake *fakeHarness) ID() string       { return "kiro" }
func (fake *fakeHarness) CostUnit() string { return harness.UnitCredits }
func (fake *fakeHarness) Catalog(context.Context) harness.Catalog {
	return harness.Catalog{ID: "kiro", Name: "Kiro", Available: true}
}
func (fake *fakeHarness) NewSession(context.Context, harness.Setup) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.sessions++
	return "kiro-" + string(rune('a'+fake.sessions)), nil
}
func (fake *fakeHarness) ResumeSession(context.Context, string, harness.Setup) error { return nil }
func (fake *fakeHarness) Configure(context.Context, string, harness.Selection) error { return nil }
func (fake *fakeHarness) RunCommand(context.Context, string, string) error           { return nil }
func (fake *fakeHarness) CanSteer() bool                                             { return false }
func (fake *fakeHarness) Steer(context.Context, string, string) error                { return nil }
func (fake *fakeHarness) TakeBackSteers(context.Context, string) []string            { return nil }
func (fake *fakeHarness) Cancel(string) error                                        { return nil }
func (fake *fakeHarness) Close(context.Context) error                                { return nil }
func (fake *fakeHarness) Prompt(ctx context.Context, id string, prompt harness.Prompt) (harness.StopReason, error) {
	fake.mutex.Lock()
	fake.prompts = append(fake.prompts, prompt.Text)
	reply, release := fake.reply, fake.release
	fake.mutex.Unlock()
	if release != nil {
		<-release
	}
	fake.listener(harness.Event{HarnessSessionID: id, Kind: harness.EventTextDelta, Text: reply})
	return harness.StopEndTurn, nil
}

func (fake *fakeHarness) lastPrompt() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.prompts[len(fake.prompts)-1]
}

type nopPublisher struct{}

func (nopPublisher) Publish(api.Event) {}

func (nopPublisher) PublishTo(string, api.Event) {}

type fixture struct {
	service  *Service
	sessions *session.Service
	store    *store.Store
	harness  *fakeHarness
	bot      store.Bot
	now      *time.Time
}

func newFixture(t *testing.T, reply string) fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	fake := &fakeHarness{reply: reply}
	now := time.Date(2026, 12, 14, 7, 0, 0, 0, jakarta)
	clock := func() time.Time { return now }
	sessions := session.NewService(session.Options{Store: database, Harnesses: []harness.Harness{fake}, Publisher: nopPublisher{}, Now: clock})
	fake.listener = sessions.HandleHarnessEvent
	chat, err := sessions.CreateBotChat(context.Background(), directory, "Watcher", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}
	bot := store.Bot{ID: "bot1", Name: "Watcher", SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}
	if err := database.CreateBot(context.Background(), bot); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	service := NewService(Options{Store: database, Sessions: sessions, Publisher: nopPublisher{}, Location: jakarta, Now: clock})
	return fixture{service: service, sessions: sessions, store: database, harness: fake, bot: bot, now: &now}
}

func (test fixture) create(t *testing.T, name string, schedule string) store.Routine {
	t.Helper()
	created, err := test.service.Create(context.Background(), test.bot.ID, name, "Check the GitHub notifications.", json.RawMessage(schedule))
	if err != nil {
		t.Fatalf("create routine: %v", err)
	}
	return created
}

func (test fixture) makeDue(t *testing.T, routine store.Routine, since time.Duration) {
	t.Helper()
	routine.NextRunAt = test.now.Add(-since)
	if err := test.store.UpdateRoutine(context.Background(), routine); err != nil {
		t.Fatalf("make due: %v", err)
	}
}

func (test fixture) waitForRuns(t *testing.T, routineID string, count int) []store.RoutineRun {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		runs, _ := test.store.RecentRuns(context.Background(), routineID, 10)
		if len(runs) >= count && !test.service.IsRunning(routineID) {
			return runs
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected %d finished runs, got %d", count, len(runs))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (test fixture) chatItems(t *testing.T) []api.Item {
	t.Helper()
	items, err := test.sessions.Items(context.Background(), test.bot.SessionID)
	if err != nil {
		t.Fatalf("chat items: %v", err)
	}
	return items
}

func TestANewRoutineIsDueAtItsNextScheduledTime(t *testing.T) {
	test := newFixture(t, "")

	created := test.create(t, "GitHub check", `{"daily": "08:00"}`)

	if !created.NextRunAt.Equal(at(14, 8, 0)) {
		t.Fatalf("expected 08:00 today, got %v", created.NextRunAt)
	}
}

func TestRoutineNamesAreUniquePerBot(t *testing.T) {
	test := newFixture(t, "")
	test.create(t, "GitHub check", `{"daily": "08:00"}`)

	_, err := test.service.Create(context.Background(), test.bot.ID, "github CHECK", "again", json.RawMessage(`{"every": "1h"}`))

	if err == nil {
		t.Fatal("a second routine with the same name must be refused")
	}
}

func TestResumingAPausedRoutineSchedulesItFromNow(t *testing.T) {
	test := newFixture(t, "")
	created := test.create(t, "Disk check", `{"every": "6h"}`)
	test.service.SetPausedByID(context.Background(), created.ID, true)
	*test.now = test.now.Add(24 * time.Hour)

	test.service.SetPausedByID(context.Background(), created.ID, false)

	resumed, _ := test.store.Routine(context.Background(), created.ID)
	if resumed.Paused || !resumed.NextRunAt.Equal(test.now.Add(6*time.Hour)) {
		t.Fatalf("expected an active routine due in 6 h, got %+v", resumed)
	}
}

func TestADueRoutineRunsInItsOwnSessionAndPostsItsResultInTheChat(t *testing.T) {
	test := newFixture(t, "2 PRs need your review.")
	created := test.create(t, "GitHub check", `{"every": "1h"}`)
	test.makeDue(t, created, 0)

	test.service.tick(context.Background())

	runs := test.waitForRuns(t, created.ID, 1)
	if runs[0].Status != store.RunPosted || runs[0].SessionID == test.bot.SessionID {
		t.Fatalf("expected a posted run in its own session, got %+v", runs[0])
	}
	items := test.chatItems(t)
	if len(items) != 1 || items[0].Routine != "GitHub check" || items[0].Text != "2 PRs need your review." {
		t.Fatalf("expected the result in the chat with its routine label, got %+v", items)
	}
	prompt := test.harness.lastPrompt()
	if !strings.Contains(prompt, "<miko_routine>") || !strings.Contains(prompt, "Check the GitHub notifications.") {
		t.Fatalf("unexpected run prompt %q", prompt)
	}
	rescheduled, _ := test.store.Routine(context.Background(), created.ID)
	if !rescheduled.NextRunAt.Equal(test.now.Add(time.Hour)) {
		t.Fatalf("expected the next run in 1 h, got %v", rescheduled.NextRunAt)
	}
}

func TestAQuietRunPostsNothing(t *testing.T) {
	test := newFixture(t, "NO_UPDATE")
	created := test.create(t, "GitHub check", `{"every": "1h"}`)
	test.makeDue(t, created, 0)

	test.service.tick(context.Background())

	runs := test.waitForRuns(t, created.ID, 1)
	if runs[0].Status != store.RunQuiet || len(test.chatItems(t)) != 0 {
		t.Fatalf("expected a quiet run and an untouched chat, got %+v", runs[0])
	}
}

func TestAMissedRunCatchesUpOnceAndIsToldHowLateItIs(t *testing.T) {
	test := newFixture(t, "done")
	created := test.create(t, "GitHub check", `{"every": "1h"}`)
	test.makeDue(t, created, 3*time.Hour)

	test.service.tick(context.Background())
	test.waitForRuns(t, created.ID, 1)
	test.service.tick(context.Background())

	runs := test.waitForRuns(t, created.ID, 1)
	if len(runs) != 1 || !strings.Contains(test.harness.lastPrompt(), "3 h 0 min late") {
		t.Fatalf("expected one late catch-up run, got %d runs and prompt %q", len(runs), test.harness.lastPrompt())
	}
}

func TestRoutineResultsAreHandedToTheChatOnlyOnce(t *testing.T) {
	test := newFixture(t, "2 PRs need your review.")
	created := test.create(t, "GitHub check", `{"every": "1h"}`)
	test.makeDue(t, created, 0)
	test.service.tick(context.Background())
	test.waitForRuns(t, created.ID, 1)

	first := test.service.TakeChatUpdates(context.Background(), test.bot.ID)
	second := test.service.TakeChatUpdates(context.Background(), test.bot.ID)

	if !strings.Contains(first, "GitHub check") || !strings.Contains(first, "2 PRs need your review.") || second != "" {
		t.Fatalf("got %q then %q", first, second)
	}
}

func TestAOneTimeRoutineIsGoneAfterItRuns(t *testing.T) {
	test := newFixture(t, "Reminder: call the bank.")
	created := test.create(t, "Bank reminder", `{"once": "2026-12-14T09:00"}`)
	test.makeDue(t, created, 0)

	test.service.tick(context.Background())
	test.waitForRuns(t, created.ID, 1)

	if _, err := test.store.Routine(context.Background(), created.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected the routine deleted, got %v", err)
	}
	if update := test.service.TakeChatUpdates(context.Background(), test.bot.ID); !strings.Contains(update, "call the bank") {
		t.Fatalf("its result must still reach the chat, got %q", update)
	}
}

func TestRunNowRefusesWhileTheRoutineIsRunning(t *testing.T) {
	test := newFixture(t, "done")
	test.harness.release = make(chan struct{})
	created := test.create(t, "GitHub check", `{"every": "1h"}`)
	test.service.RunNow(context.Background(), created.ID)

	err := test.service.RunNow(context.Background(), created.ID)
	close(test.harness.release)

	if !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("expected ErrAlreadyRunning, got %v", err)
	}
	test.waitForRuns(t, created.ID, 1)
}

func TestARunWithOnlyAnErrorCountsAsFailed(t *testing.T) {
	items := []api.Item{{Kind: api.ItemError, Text: "kiro crashed"}}

	result := outcomeOf(items)

	if result.Status != store.RunFailed || result.Result != "kiro crashed" {
		t.Fatalf("got %+v", result)
	}
}
