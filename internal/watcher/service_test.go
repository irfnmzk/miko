package watcher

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
	reply := fake.reply
	fake.mutex.Unlock()
	fake.listener(harness.Event{HarnessSessionID: id, Kind: harness.EventTextDelta, Text: reply})
	return harness.StopEndTurn, nil
}

func (fake *fakeHarness) promptCount() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.prompts)
}

func (fake *fakeHarness) lastPrompt() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.prompts[len(fake.prompts)-1]
}

type nopPublisher struct{}

func (nopPublisher) Publish(api.Event) {}

func (nopPublisher) PublishTo(string, api.Event) {}

type fakeTool struct {
	mutex  sync.Mutex
	result string
	err    error
	calls  int
}

func (fake *fakeTool) call(ctx context.Context, botID string, tool string, arguments json.RawMessage) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.calls++
	return fake.result, fake.err
}

func (fake *fakeTool) answer(result string, err error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.result, fake.err = result, err
}

func (fake *fakeTool) callCount() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.calls
}

type fixture struct {
	service  *Service
	sessions *session.Service
	store    *store.Store
	harness  *fakeHarness
	tool     *fakeTool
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
	now := at(14, 10, 0)
	clock := func() time.Time { return now }
	sessions := session.NewService(session.Options{Store: database, Harnesses: []harness.Harness{fake}, Publisher: nopPublisher{}, Now: clock})
	fake.listener = sessions.HandleHarnessEvent
	chat, err := sessions.CreateBotChat(context.Background(), directory, "Scout", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}
	bot := store.Bot{ID: "bot1", Name: "Scout", SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}
	if err := database.CreateBot(context.Background(), bot); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	tool := &fakeTool{result: `{"items": [{"id": 1, "state": "open"}]}`}
	service := NewService(Options{Store: database, Sessions: sessions, Publisher: nopPublisher{}, Call: tool.call, Location: jakarta, Now: clock})
	return fixture{service: service, sessions: sessions, store: database, harness: fake, tool: tool, bot: bot, now: &now}
}

func reviewSpec() Spec {
	return Spec{Name: "Reviews", Tool: "github__notifications", Items: "items", Key: "id", Watch: []string{"state"}, Every: "10m", Instruction: "Tell me about new review requests."}
}

func (test fixture) create(t *testing.T, spec Spec) store.Watcher {
	t.Helper()
	created, _, err := test.service.Create(context.Background(), test.bot.ID, spec)
	if err != nil {
		t.Fatalf("create watcher: %v", err)
	}
	return created
}

func (test fixture) checkNow(t *testing.T, watcher store.Watcher) {
	t.Helper()
	current, err := test.store.Watcher(context.Background(), watcher.ID)
	if err != nil {
		t.Fatalf("load watcher: %v", err)
	}
	test.service.check(context.Background(), current)
}

func (test fixture) reload(t *testing.T, watcher store.Watcher) store.Watcher {
	t.Helper()
	current, err := test.store.Watcher(context.Background(), watcher.ID)
	if err != nil {
		t.Fatalf("load watcher: %v", err)
	}
	return current
}

func (test fixture) chatItems(t *testing.T) []api.Item {
	t.Helper()
	items, err := test.sessions.Items(context.Background(), test.bot.SessionID)
	if err != nil {
		t.Fatalf("chat items: %v", err)
	}
	return items
}

func (test fixture) runs(t *testing.T, watcher store.Watcher) []store.WatcherRun {
	t.Helper()
	runs, err := test.store.RecentWatcherRuns(context.Background(), watcher.ID, 50)
	if err != nil {
		t.Fatalf("runs: %v", err)
	}
	return runs
}

func TestCreatingAWatcherShowsWhatItFoundAndKeepsItAsTheStart(t *testing.T) {
	test := newFixture(t, "")

	created, preview, err := test.service.Create(context.Background(), test.bot.ID, reviewSpec())

	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if preview.Count != 1 || preview.Keys[0] != "1" || !strings.Contains(preview.Describe(), "starting point") {
		t.Fatalf("unexpected preview %+v", preview)
	}
	if len(DecodeSeen(created.Seen)) != 1 {
		t.Fatalf("the found items must be the baseline, got %s", created.Seen)
	}
	if !created.NextCheckAt.Equal(test.now.Add(10 * time.Minute)) {
		t.Fatalf("expected the next check in 10 min, got %v", created.NextCheckAt)
	}
}

func TestAWatcherWithAWrongPathIsNotCreated(t *testing.T) {
	test := newFixture(t, "")
	spec := reviewSpec()
	spec.Items = "data.items"

	_, _, err := test.service.Create(context.Background(), test.bot.ID, spec)

	if err == nil || !strings.Contains(err.Error(), "items") {
		t.Fatalf("expected the error to name the real keys, got %v", err)
	}
	watchers, _ := test.service.Watchers(context.Background(), test.bot.ID)
	if len(watchers) != 0 {
		t.Fatal("nothing must be saved")
	}
}

func TestAToolThatCannotBeCalledRefusesTheWatcher(t *testing.T) {
	test := newFixture(t, "")
	test.tool.answer("", errors.New("watchers can only call tools that run without asking the user"))

	_, _, err := test.service.Create(context.Background(), test.bot.ID, reviewSpec())

	if err == nil {
		t.Fatal("a watcher on a tool that asks first must be refused")
	}
}

func TestChecksMoreOftenThanFiveMinutesAreRefused(t *testing.T) {
	test := newFixture(t, "")
	spec := reviewSpec()
	spec.Every = "1m"

	if _, _, err := test.service.Create(context.Background(), test.bot.ID, spec); err == nil {
		t.Fatal("every 1m must be refused")
	}
}

func TestABotKeepsAtMostTenWatchers(t *testing.T) {
	test := newFixture(t, "")
	for index := 0; index < maxWatchersPerBot; index++ {
		spec := reviewSpec()
		spec.Name = "Watcher " + string(rune('A'+index))
		test.create(t, spec)
	}

	_, _, err := test.service.Create(context.Background(), test.bot.ID, reviewSpec())

	if err == nil || !strings.Contains(err.Error(), "most") {
		t.Fatalf("expected the eleventh watcher to be refused, got %v", err)
	}
}

func TestANewItemWakesTheBotAndItsReplyIsPostedInTheChat(t *testing.T) {
	test := newFixture(t, "Ana asked you to review #13.")
	created := test.create(t, reviewSpec())
	test.tool.answer(`{"items": [{"id": 1, "state": "open"}, {"id": 2, "title": "Review #13", "state": "open"}]}`, nil)

	test.checkNow(t, created)

	prompt := test.harness.lastPrompt()
	if !strings.Contains(prompt, "<miko_watcher>") || !strings.Contains(prompt, "Review #13") || !strings.Contains(prompt, "1 new, 0 changed") {
		t.Fatalf("unexpected wake prompt %q", prompt)
	}
	items := test.chatItems(t)
	if len(items) != 1 || items[0].Watcher != "Reviews" || items[0].Text != "Ana asked you to review #13." {
		t.Fatalf("expected the reply in the chat with its watcher label, got %+v", items)
	}
	runs := test.runs(t, created)
	if len(runs) != 1 || runs[0].Status != store.RunPosted || runs[0].Events != 1 {
		t.Fatalf("expected one posted run, got %+v", runs)
	}
}

func TestAChangedWatchedFieldWakesTheBotWithBeforeAndAfter(t *testing.T) {
	test := newFixture(t, "NO_UPDATE")
	created := test.create(t, reviewSpec())
	test.tool.answer(`{"items": [{"id": 1, "state": "merged"}]}`, nil)

	test.checkNow(t, created)

	if !strings.Contains(test.harness.lastPrompt(), "state: open → merged") {
		t.Fatalf("expected the change in the prompt, got %q", test.harness.lastPrompt())
	}
}

func TestNothingNewWakesNobodyAndSpendsNothing(t *testing.T) {
	test := newFixture(t, "")
	created := test.create(t, reviewSpec())

	test.checkNow(t, created)

	if test.harness.promptCount() != 0 {
		t.Fatal("an unchanged result must not wake the bot")
	}
	if test.reload(t, created).LastCheckedAt.IsZero() {
		t.Fatal("the check time must be saved")
	}
}

func TestAQuietReplyPostsNothing(t *testing.T) {
	test := newFixture(t, "NO_UPDATE")
	created := test.create(t, reviewSpec())
	test.tool.answer(`{"items": [{"id": 1, "state": "open"}, {"id": 2, "state": "open"}]}`, nil)

	test.checkNow(t, created)

	if len(test.chatItems(t)) != 0 {
		t.Fatal("a quiet run must post nothing")
	}
	if runs := test.runs(t, created); runs[0].Status != store.RunQuiet {
		t.Fatalf("expected a quiet run, got %+v", runs[0])
	}
}

func TestTenFailedChecksInARowPauseTheWatcherAndTellTheUser(t *testing.T) {
	test := newFixture(t, "")
	created := test.create(t, reviewSpec())
	test.tool.answer("", errors.New("GitHub did not answer"))

	for index := 0; index < failuresBeforePause; index++ {
		test.checkNow(t, created)
	}

	paused := test.reload(t, created)
	if !paused.Paused || !strings.Contains(paused.PausedReason, "GitHub did not answer") {
		t.Fatalf("expected a paused watcher with the reason, got %+v", paused)
	}
	items := test.chatItems(t)
	if len(items) != 1 || items[0].Watcher != "Reviews" || !strings.Contains(items[0].Text, "Paused") {
		t.Fatalf("expected one notice in the chat, got %+v", items)
	}
}

func TestASuccessfulCheckClearsEarlierFailures(t *testing.T) {
	test := newFixture(t, "")
	created := test.create(t, reviewSpec())
	test.tool.answer("", errors.New("timeout"))
	test.checkNow(t, created)
	test.tool.answer(`{"items": [{"id": 1, "state": "open"}]}`, nil)

	test.checkNow(t, created)

	if current := test.reload(t, created); current.Failures != 0 || current.LastError != "" {
		t.Fatalf("expected failures cleared, got %+v", current)
	}
}

func TestAWatcherThatWakesTheBotTooOftenIsPaused(t *testing.T) {
	test := newFixture(t, "NO_UPDATE")
	created := test.create(t, Spec{Name: "Clock", Tool: "time__now", Every: "5m", Instruction: "Say the time."})
	for index := 0; index <= wakesPerDay; index++ {
		test.tool.answer("tick "+string(rune('a'+index)), nil)
		test.checkNow(t, created)
	}

	paused := test.reload(t, created)

	if !paused.Paused || !strings.Contains(paused.PausedReason, "stricter") {
		t.Fatalf("expected a watcher paused for waking too often, got %+v", paused)
	}
	if test.harness.promptCount() != wakesPerDay {
		t.Fatalf("expected %d wakes before the pause, got %d", wakesPerDay, test.harness.promptCount())
	}
}

func TestADueWatcherOutsideItsHoursWaitsForTheMorning(t *testing.T) {
	test := newFixture(t, "")
	spec := reviewSpec()
	spec.Between = []string{"06:00", "23:00"}
	created := test.create(t, spec)
	*test.now = at(14, 23, 30)
	test.store.ScheduleWatcher(context.Background(), created.ID, *test.now)
	calls := test.tool.callCount()

	test.service.tick(context.Background())

	if test.tool.callCount() != calls {
		t.Fatal("no call may be made outside the window")
	}
	if next := test.reload(t, created).NextCheckAt; !next.Equal(at(15, 6, 0)) {
		t.Fatalf("expected the next check at 06:00, got %v", next)
	}
}

func TestChangingTheFilterStartsAgainFromNow(t *testing.T) {
	test := newFixture(t, "")
	created := test.create(t, reviewSpec())
	test.tool.answer(`{"items": [{"id": 1, "state": "open"}, {"id": 2, "state": "open"}]}`, nil)
	key := "id"
	items := "items"

	_, preview, err := test.service.Update(context.Background(), test.bot.ID, "reviews", Change{Key: &key, Items: &items, Watch: &[]string{}})

	if err != nil || preview == nil || preview.Count != 2 {
		t.Fatalf("expected a fresh preview of 2 items, got %+v %v", preview, err)
	}
	if len(DecodeSeen(test.reload(t, created).Seen)) != 2 {
		t.Fatal("the new result must be the new starting point")
	}
}

func TestResumingClearsTheReasonItWasPaused(t *testing.T) {
	test := newFixture(t, "")
	created := test.create(t, reviewSpec())
	test.store.PauseWatcher(context.Background(), created.ID, "it failed")

	test.service.SetPausedByID(context.Background(), created.ID, false)

	if resumed := test.reload(t, created); resumed.Paused || resumed.PausedReason != "" {
		t.Fatalf("expected an active watcher, got %+v", resumed)
	}
}

func TestRunResultsReachTheChatSessionOnce(t *testing.T) {
	test := newFixture(t, "Ana asked you to review #13.")
	created := test.create(t, reviewSpec())
	test.tool.answer(`{"items": [{"id": 1, "state": "open"}, {"id": 2, "state": "open"}]}`, nil)
	test.checkNow(t, created)

	first := test.service.TakeChatUpdates(context.Background(), test.bot.ID)
	second := test.service.TakeChatUpdates(context.Background(), test.bot.ID)

	if !strings.Contains(first, "Reviews") || second != "" {
		t.Fatalf("expected the result once, got %q then %q", first, second)
	}
}
