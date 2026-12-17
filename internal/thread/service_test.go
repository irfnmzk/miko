package thread

import (
	"context"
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
	sessions int
	prompts  []string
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
func (fake *fakeHarness) Cancel(string) error                                        { return nil }
func (fake *fakeHarness) Close(context.Context) error                                { return nil }
func (fake *fakeHarness) promptsContaining(text string) []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	var matching []string
	for _, prompt := range fake.prompts {
		if strings.Contains(prompt, text) {
			matching = append(matching, prompt)
		}
	}
	return matching
}

func (fake *fakeHarness) Prompt(ctx context.Context, id string, prompt harness.Prompt) (harness.StopReason, error) {
	fake.mutex.Lock()
	fake.prompts = append(fake.prompts, prompt.Text)
	fake.mutex.Unlock()
	fake.listener(harness.Event{HarnessSessionID: id, Kind: harness.EventTextDelta, Text: "On it."})
	return harness.StopEndTurn, nil
}

type nopPublisher struct{}

func (nopPublisher) Publish(api.Event) {}

type fixture struct {
	service  *Service
	sessions *session.Service
	store    *store.Store
	harness  *fakeHarness
	bot      store.Bot
	now      *time.Time
	commands *[]string
	finished chan string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	fake := &fakeHarness{}
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	sessions := session.NewService(session.Options{Store: database, Harnesses: []harness.Harness{fake}, Publisher: nopPublisher{}, Now: clock})
	fake.listener = sessions.HandleHarnessEvent
	ctx := context.Background()
	chat, err := sessions.CreateBotChat(ctx, directory, "Dev", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}
	bot := store.Bot{ID: "dev", OwnerID: "irfan", Name: "Dev", SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}
	if err := database.CreateBot(ctx, bot); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	commands := []string{}
	service := NewService(Options{
		Store:     database,
		Sessions:  sessions,
		Publisher: nopPublisher{},
		Home:      func(botID string) string { return "/home/miko/bots/" + botID + "/home" },
		RunInHome: func(ctx context.Context, botID string, line string) (string, error) {
			commands = append(commands, line)
			return "", nil
		},
		Now: func() time.Time { return now },
	})
	t.Cleanup(func() { waitAllIdle(t, sessions, database, bot) })
	finished := make(chan string, 100)
	sessions.SetTurnListener(func(ctx context.Context, turn session.FinishedTurn) {
		service.OnTurnFinished(ctx, turn)
		finished <- turn.Session.ID
	})
	return fixture{service: service, sessions: sessions, store: database, harness: fake, bot: bot, now: &now, commands: &commands, finished: finished}
}

func (test fixture) start(t *testing.T, title string) store.Thread {
	t.Helper()
	started, err := test.service.Start(context.Background(), StartRequest{BotID: test.bot.ID, Title: title, Text: "Review PR #42 in miko.", StartedBy: "bot"})
	if err != nil {
		t.Fatalf("start thread: %v", err)
	}
	test.waitFinished(t, started.SessionID)
	return started
}

func (test fixture) waitFinished(t *testing.T, sessionID string) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case finished := <-test.finished:
			if finished == sessionID {
				return
			}
		case <-deadline:
			t.Fatalf("no turn in %s finished", sessionID)
		}
	}
}

func waitAllIdle(t *testing.T, sessions *session.Service, database *store.Store, bot store.Bot) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for anyRunning(sessions, database, bot) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
}

func anyRunning(sessions *session.Service, database *store.Store, bot store.Bot) bool {
	if sessions.IsRunning(bot.SessionID) {
		return true
	}
	threads, _ := database.ThreadsOfBot(context.Background(), bot.ID)
	for _, thread := range threads {
		if sessions.IsRunning(thread.SessionID) {
			return true
		}
	}
	return false
}

func (test fixture) waitIdle(t *testing.T, sessionID string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for test.sessions.IsRunning(sessionID) {
		if time.Now().After(deadline) {
			t.Fatalf("turn in %s did not end", sessionID)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (test fixture) waitForWakes(t *testing.T, count int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for len(test.harness.promptsContaining("<miko_thread_done>")) < count {
		if time.Now().After(deadline) {
			t.Fatalf("the main chat was not woken %d times", count)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (test fixture) thread(t *testing.T, id string) store.Thread {
	t.Helper()
	found, err := test.store.Thread(context.Background(), id)
	if err != nil {
		t.Fatalf("read thread: %v", err)
	}
	return found
}

func (test fixture) mainChatThreadEvents(t *testing.T) []string {
	t.Helper()
	items, err := test.sessions.Items(context.Background(), test.bot.SessionID)
	if err != nil {
		t.Fatalf("main chat items: %v", err)
	}
	events := []string{}
	for _, item := range items {
		if item.Thread != nil {
			events = append(events, string(item.Thread.Event))
		}
	}
	return events
}

func TestAThreadWorksInItsOwnSessionAndLeavesTheMainChatFree(t *testing.T) {
	test := newFixture(t)

	started := test.start(t, "Review PR #42")

	if started.SessionID == test.bot.SessionID || started.State != store.ThreadOpen {
		t.Fatalf("expected an open thread in its own session, got %+v", started)
	}
	for _, prompt := range test.harness.promptsContaining("Review PR #42 in miko.") {
		if strings.Contains(prompt, "<miko_thread_done>") {
			t.Fatal("expected the request only in the thread's own session")
		}
	}
	if len(test.harness.promptsContaining("Review PR #42 in miko.")) == 0 {
		t.Fatal("expected the thread to get the request")
	}
}

func TestAThreadIsReadyWhenItsTurnEndsAndOnlyItsStartShowsAsALine(t *testing.T) {
	test := newFixture(t)

	started := test.start(t, "Review PR #42")

	ready := test.thread(t, started.ID)
	if ready.State != store.ThreadReady || ready.Summary != "On it." {
		t.Fatalf("expected the thread ready with its last reply, got %+v", ready)
	}
	if events := test.mainChatThreadEvents(t); strings.Join(events, ",") != "started" {
		t.Fatalf("expected only a started line in the main chat, got %v", events)
	}
}

func TestTheMainChatIsWokenWithTheThreadsLastReply(t *testing.T) {
	test := newFixture(t)

	started := test.start(t, "Review PR #42")
	test.waitForWakes(t, 1)

	woken := test.harness.promptsContaining("<miko_thread_done>")
	if len(woken) != 1 || !strings.Contains(woken[0], started.ID) || !strings.Contains(woken[0], "On it.") {
		t.Fatalf("expected the main chat woken once with the reply, got %v", woken)
	}
}

func TestATurnTheUserDroveInTheThreadDoesNotWakeTheMainChat(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	test.waitForWakes(t, 1)
	test.waitFinished(t, test.bot.SessionID)

	test.sessions.SendMessage(context.Background(), started.SessionID, api.SendMessageRequest{Text: "also fix the typo"})
	test.waitFinished(t, started.SessionID)
	before := 1

	if after := len(test.harness.promptsContaining("<miko_thread_done>")); after != before {
		t.Fatalf("expected no new wake, got %d after %d", after, before)
	}
	if test.thread(t, started.ID).State != store.ThreadReady {
		t.Fatal("expected the thread ready again")
	}
}

func TestANewTurnReopensAReadyOrFinishedThread(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.ID)

	test.service.TurnStarted(ctx, started.SessionID)

	reopened := test.thread(t, started.ID)
	if reopened.State != store.ThreadOpen || !reopened.FinishedAt.IsZero() {
		t.Fatalf("expected the thread open again, got %+v", reopened)
	}
}

func TestFinishingKeepsTheFolderAndPostsAFinishedLine(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	if err := test.service.Finish(ctx, started.ID); err != nil {
		t.Fatalf("finish: %v", err)
	}

	if test.thread(t, started.ID).State != store.ThreadFinished {
		t.Fatal("expected the thread finished")
	}
	if len(*test.commands) != 0 {
		t.Fatalf("expected the folder kept, got commands %v", *test.commands)
	}
	events := test.mainChatThreadEvents(t)
	if strings.Join(events, ",") != "started,finished" {
		t.Fatalf("expected a finished line after the started one, got %v", events)
	}
}

func TestFinishingTwiceIsRefused(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.ID)

	if err := test.service.Finish(ctx, started.ID); err != ErrAlreadyFinished {
		t.Fatalf("expected ErrAlreadyFinished, got %v", err)
	}
}

func TestOnlyFinishedThreadsCanBeCleanedUp(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	if err := test.service.CleanUp(ctx, test.bot.ID, started.ID); err == nil {
		t.Fatal("expected cleaning an open thread to be refused")
	}
	test.service.Finish(ctx, started.ID)
	if err := test.service.CleanUp(ctx, test.bot.ID, started.ID); err != nil {
		t.Fatalf("clean up: %v", err)
	}

	if test.thread(t, started.ID).State != store.ThreadCleaned {
		t.Fatal("expected the thread cleaned")
	}
	folder := "/home/miko/bots/dev/home/threads/" + started.ID
	if len(*test.commands) != 1 || !strings.HasSuffix((*test.commands)[0], " miko-clean-up '"+folder+"'") {
		t.Fatalf("expected the clean-up script for %s, got %v", folder, *test.commands)
	}
}

func TestStartingPastTheOpenLimitIsRefused(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	test.store.SaveThreadSettings(ctx, test.bot.ID, store.ThreadSettings{AskFirst: true, MaxOpen: 1, CloseReadyDays: 7})
	test.start(t, "Review PR #42")

	_, err := test.service.Start(ctx, StartRequest{BotID: test.bot.ID, Title: "Fix login test", Text: "Fix it."})

	if err == nil || !strings.Contains(err.Error(), "already has 1 open threads") {
		t.Fatalf("expected the limit to refuse, got %v", err)
	}
}

func TestReadyThreadsCloseAfterTheBotsDays(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	*test.now = test.now.Add(6 * day)
	test.service.Check(ctx)
	if test.thread(t, started.ID).State != store.ThreadReady {
		t.Fatal("expected the thread still ready after 6 days")
	}
	*test.now = test.now.Add(day)
	test.service.Check(ctx)

	if test.thread(t, started.ID).State != store.ThreadFinished {
		t.Fatal("expected the thread closed after 7 days")
	}
	events := test.mainChatThreadEvents(t)
	if events[len(events)-1] != "closed" {
		t.Fatalf("expected a closed post, got %v", events)
	}
}

func TestTenExchangesWithoutTheUserAreAllowedAndTheEleventhIsRefused(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.waitForWakes(t, 1)
	test.service.UserSpoke(ctx, test.bot.SessionID)

	for round := 0; round < maxExchangesWithoutUser/2; round++ {
		if err := test.service.MessageFromMainChat(ctx, test.bot.ID, started.ID, "Check the docs too."); err != nil {
			t.Fatalf("message %d: %v", round, err)
		}
		test.waitForWakes(t, round+2)
	}

	if err := test.service.MessageFromThread(ctx, started.SessionID, "Done, anything else?"); err != errTooManyExchanges {
		t.Fatalf("expected the eleventh message refused, got %v", err)
	}
}

func TestTheUserSpeakingResetsTheExchangeCount(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	for count := 0; count < maxExchangesWithoutUser; count++ {
		test.service.MessageFromMainChat(ctx, test.bot.ID, started.ID, "Check the docs too.")
		test.waitIdle(t, started.SessionID)
	}

	test.service.UserSpoke(ctx, test.bot.SessionID)

	if err := test.service.MessageFromMainChat(ctx, test.bot.ID, started.ID, "One more."); err != nil {
		t.Fatalf("expected the count reset after the user spoke, got %v", err)
	}
	test.waitIdle(t, started.SessionID)
}

func TestANoteFromAThreadWakesTheMainChatAndShowsALine(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	if err := test.service.MessageFromThread(ctx, started.SessionID, "Two fixes needed; start a deploy thread after."); err != nil {
		t.Fatalf("message main chat: %v", err)
	}
	test.waitIdle(t, test.bot.SessionID)

	if len(test.harness.promptsContaining("Two fixes needed; start a deploy thread after.")) == 0 {
		t.Fatal("expected the main chat woken with the note")
	}
	events := test.mainChatThreadEvents(t)
	if events[len(events)-1] != "note" {
		t.Fatalf("expected a note line in the main chat, got %v", events)
	}
}

func TestTheMainChatCannotMessageAFinishedThread(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.ID)

	if err := test.service.MessageFromMainChat(ctx, test.bot.ID, started.ID, "One more thing."); err != errThreadFinished {
		t.Fatalf("expected errThreadFinished, got %v", err)
	}
}

func TestUpdatesReportEachChangeOnce(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	started, err := test.service.StartEmpty(ctx, test.bot.ID, "irfan")
	if err != nil {
		t.Fatalf("start empty: %v", err)
	}
	started.Title = "Fix the login redirect"
	test.store.UpdateThread(ctx, started)

	test.sessions.SendMessage(ctx, started.SessionID, api.SendMessageRequest{Text: "Fix the login redirect"})
	test.waitFinished(t, started.SessionID)
	first := test.service.TakeUpdates(ctx, test.bot.ID)
	second := test.service.TakeUpdates(ctx, test.bot.ID)

	if !strings.Contains(first, "is ready for the user: On it.") || second != "" {
		t.Fatalf("expected the ready update once, got %q then %q", first, second)
	}
}

func TestFinishedThreadsWithFoldersAreMentionedOnceAfterThirtyDays(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.ID)
	test.service.TakeUpdates(ctx, test.bot.ID)

	*test.now = test.now.Add(31 * day)
	first := test.service.TakeUpdates(ctx, test.bot.ID)
	second := test.service.TakeUpdates(ctx, test.bot.ID)

	if !strings.Contains(first, "folder is still on your computer") || second != "" {
		t.Fatalf("expected one leftover note, got %q then %q", first, second)
	}
}

func TestAnEmptyThreadIsNamedAfterTheUsersFirstMessage(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	started, err := test.service.StartEmpty(ctx, test.bot.ID, "irfan")
	if err != nil {
		t.Fatalf("start empty thread: %v", err)
	}
	if started.Title != UntitledThread || len(test.harness.promptsContaining("")) != 0 {
		t.Fatalf("expected an untitled thread with no turn, got %+v", started)
	}
	if updates := test.service.TakeUpdates(ctx, test.bot.ID); updates != "" {
		t.Fatalf("expected no update for an untitled thread, got %q", updates)
	}

	test.sessions.SendMessage(ctx, started.SessionID, api.SendMessageRequest{Text: "Compare CI vendors for miko\nWe use GitHub Actions now."})
	test.service.TurnStarted(ctx, started.SessionID)
	test.waitIdle(t, started.SessionID)

	if named := test.thread(t, started.ID); named.Title != "Compare CI vendors for miko" {
		t.Fatalf("expected the first line as title, got %q", named.Title)
	}
	if updates := test.service.TakeUpdates(ctx, test.bot.ID); !strings.Contains(updates, "Compare CI vendors for miko") {
		t.Fatalf("expected the named thread reported, got %q", updates)
	}
}

func TestABotStartedThreadOpensWithTheRequestAsItsFirstLine(t *testing.T) {
	test := newFixture(t)

	started := test.start(t, "Review PR #42")

	items, _ := test.sessions.Items(context.Background(), started.SessionID)
	first := items[0]
	if first.Thread == nil || first.Thread.Event != api.ThreadEventRequest || first.Text != "Review PR #42 in miko." {
		t.Fatalf("expected the request as the first line, got %+v", first)
	}
}

func TestTheThreadBlockTellsTheThreadWhenToNoteItsMainChat(t *testing.T) {
	test := newFixture(t)
	thread := store.Thread{ID: "t7", BotID: test.bot.ID, Title: "Review PR #42"}

	fresh := test.service.PromptBlock(thread, true)
	later := test.service.PromptBlock(thread, false)

	for _, want := range []string{"message_main_chat", "a blocker your main chat can help with", "a problem worth raising on its own", "/home/miko/bots/dev/home/threads/t7", "~/repos/<name>", "-b miko/", "propose it to your main chat"} {
		if !strings.Contains(fresh, want) {
			t.Fatalf("expected the first thread block to mention %q, got %q", want, fresh)
		}
	}
	if strings.Contains(fresh, "ready_for_review") || !strings.Contains(fresh, "miko passes it to your main chat") {
		t.Fatalf("expected the first thread block to say how a turn ends, got %q", fresh)
	}
	if !strings.Contains(later, "message_main_chat") || !strings.Contains(later, "miko/<slug>") || strings.Contains(later, "%!") {
		t.Fatalf("unexpected later thread block %q", later)
	}
}
