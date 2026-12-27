package thread

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/inbox"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/worktree"
)

type fakeHarness struct {
	mutex    sync.Mutex
	listener harness.Listener
	sessions int
	prompts  []string
	release  chan struct{}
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
	release := fake.release
	fake.mutex.Unlock()
	if release != nil {
		<-release
	}
	fake.listener(harness.Event{HarnessSessionID: id, Kind: harness.EventTextDelta, Text: "On it."})
	return harness.StopEndTurn, nil
}

type nopPublisher struct{}

func (nopPublisher) Publish(api.Event) {}

type recordingPublisher struct {
	events []api.Event
}

func (publisher *recordingPublisher) Publish(event api.Event) {
	publisher.events = append(publisher.events, event)
}

type fixture struct {
	service  *Service
	sessions *session.Service
	store    *store.Store
	harness  *fakeHarness
	bot      store.Bot
	jobs     map[string][]api.BackgroundCommand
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
	jobs := map[string][]api.BackgroundCommand{}
	sessions := session.NewService(session.Options{Store: database, Harnesses: []harness.Harness{fake}, Publisher: nopPublisher{}, Now: clock, Background: func(sessionID string) []api.BackgroundCommand { return jobs[sessionID] }})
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
		Worktrees: worktree.NewService(worktree.Options{
			Store: database,
			Home:  func(botID string) string { return "/home/miko/bots/" + botID + "/home" },
			Run: func(ctx context.Context, botID string, line string, windowsLine string) (string, error) {
				commands = append(commands, line)
				return fakeGitOutput(line), nil
			},
		}),
		Inbox: inbox.ForBotChats(database, sessions, time.Millisecond),
		Now:   func() time.Time { return now },
	})
	t.Cleanup(func() { waitAllIdle(t, sessions, database, bot) })
	finished := make(chan string, 100)
	sessions.SetTurnListener(func(ctx context.Context, turn session.FinishedTurn) {
		service.OnTurnFinished(ctx, turn)
		finished <- turn.Session.ID
	})
	return fixture{service: service, sessions: sessions, store: database, harness: fake, bot: bot, jobs: jobs, now: &now, commands: &commands, finished: finished}
}

func fakeGitOutput(line string) string {
	if strings.Contains(line, "miko-close-worktree") {
		return "deleted"
	}
	return "origin/main"
}

func (test fixture) start(t *testing.T, title string) store.Thread {
	t.Helper()
	task := test.addTask(t, title)
	started, err := test.service.Start(context.Background(), StartRequest{BotID: test.bot.ID, TaskID: task.ID, Text: "Review PR #42 in miko.", StartedBy: "bot"})
	if err != nil {
		t.Fatalf("start thread: %v", err)
	}
	test.waitFinished(t, started.SessionID)
	return started
}

func (test fixture) addTask(t *testing.T, title string) store.BotTask {
	t.Helper()
	now := test.now.UTC()
	task := store.BotTask{ID: newID()[:8], BotID: test.bot.ID, Title: title, Status: store.TaskTodo, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateBotTask(context.Background(), task); err != nil {
		t.Fatalf("add task: %v", err)
	}
	return task
}

func (test fixture) state(t *testing.T, taskID string) api.TaskState {
	t.Helper()
	task, err := test.store.BotTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("read task: %v", err)
	}
	return test.service.StateOf(context.Background(), task)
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

	if started.SessionID == test.bot.SessionID || started.TaskID == "" {
		t.Fatalf("expected a thread for a task in its own session, got %+v", started)
	}
	if len(test.harness.promptsContaining("Review PR #42 in miko.")) == 0 {
		t.Fatal("expected the thread to get the request")
	}
}

func TestAThreadTaskRemainsWorkingWhenItsTurnEndsWithoutACard(t *testing.T) {
	test := newFixture(t)

	started := test.start(t, "Review PR #42")

	if state := test.state(t, started.TaskID); state != api.TaskWorking {
		t.Fatalf("expected the task to stay working, got %s", state)
	}
	if summary := test.thread(t, started.ID).Summary; summary != "On it." {
		t.Fatalf("expected the last reply kept, got %q", summary)
	}
	if events := test.mainChatThreadEvents(t); strings.Join(events, ",") != "started" {
		t.Fatalf("expected only a started line in the main chat, got %v", events)
	}
}

func TestAThreadTaskNeedsTheUserOnlyForAPendingCard(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	card, err := test.sessions.RequestApproval(ctx, session.CardRequest{
		ChatSessionID: started.SessionID,
		BotSessionID:  started.SessionID,
		BotID:         test.bot.ID,
		Text:          "Push the branch",
	})
	if err != nil {
		t.Fatalf("request approval: %v", err)
	}
	if state := test.state(t, started.TaskID); state != api.TaskNeedsYou {
		t.Fatalf("expected the pending card to need the user, got %s", state)
	}
	if _, err := test.sessions.AnswerCard(ctx, started.SessionID, card.ID, "allow"); err != nil {
		t.Fatalf("answer approval: %v", err)
	}
	if state := test.state(t, started.TaskID); state != api.TaskWorking {
		t.Fatalf("expected the answered card to resume working, got %s", state)
	}
}

func (test fixture) setStatus(t *testing.T, taskID string, status store.TaskStatus) {
	t.Helper()
	task, err := test.store.BotTask(context.Background(), taskID)
	if err != nil {
		t.Fatalf("read task: %v", err)
	}
	task.Status = status
	if err := test.store.UpdateBotTask(context.Background(), task); err != nil {
		t.Fatalf("set status: %v", err)
	}
}

func TestABlockedTaskShowsWorkingWhileItsThreadRunsABackgroundCommand(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Watch CI")
	test.waitIdle(t, started.SessionID)
	test.setStatus(t, started.TaskID, store.TaskBlocked)
	before := test.state(t, started.TaskID)

	test.jobs[started.SessionID] = []api.BackgroundCommand{{ID: "job-1", Label: "CI"}}
	during := test.state(t, started.TaskID)
	delete(test.jobs, started.SessionID)
	after := test.state(t, started.TaskID)

	if before != api.TaskBlocked || during != api.TaskWorking || after != api.TaskBlocked {
		t.Fatalf("expected working only while the command runs, got %s, %s and %s", before, during, after)
	}
}

func TestABackgroundCommandChangingSendsTheTasksOfItsThread(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Watch CI")
	test.waitIdle(t, started.SessionID)
	test.setStatus(t, started.TaskID, store.TaskBlocked)
	test.jobs[started.SessionID] = []api.BackgroundCommand{{ID: "job-1", Label: "CI"}}
	publisher := &recordingPublisher{}
	test.service.options.Publisher = publisher

	test.service.PublishTaskOfSession(context.Background(), test.bot.SessionID)
	test.service.PublishTaskOfSession(context.Background(), started.SessionID)

	if len(publisher.events) != 1 || publisher.events[0].Type != api.EventTasksChanged || publisher.events[0].Tasks[0].State != api.TaskWorking {
		t.Fatalf("expected one update with the task working, got %+v", publisher.events)
	}
}

func TestAReadyTaskStaysReadyWhileABackgroundCommandRuns(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Build the page")
	test.waitIdle(t, started.SessionID)
	test.setStatus(t, started.TaskID, store.TaskReview)
	test.jobs[started.SessionID] = []api.BackgroundCommand{{ID: "job-1", Label: "Dev server"}}

	if state := test.state(t, started.TaskID); state != api.TaskReview {
		t.Fatalf("expected the task to stay ready, got %s", state)
	}
}

func TestABlockedTaskWithAPendingCardNeedsTheUser(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Deploy")
	test.waitIdle(t, started.SessionID)
	test.setStatus(t, started.TaskID, store.TaskBlocked)
	test.jobs[started.SessionID] = []api.BackgroundCommand{{ID: "job-1", Label: "Dev server"}}

	_, err := test.sessions.RequestApproval(context.Background(), session.CardRequest{
		ChatSessionID: started.SessionID,
		BotSessionID:  started.SessionID,
		BotID:         test.bot.ID,
		Text:          "Push the branch",
	})
	if err != nil {
		t.Fatalf("request approval: %v", err)
	}

	if state := test.state(t, started.TaskID); state != api.TaskNeedsYou {
		t.Fatalf("expected the pending card to need the user, got %s", state)
	}
}

func TestAThreadCanStartOnlyForAnOpenTaskWithoutAThread(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	_, again := test.service.Start(ctx, StartRequest{BotID: test.bot.ID, TaskID: started.TaskID, Text: "Again."})
	done := test.addTask(t, "Old work")
	done.Status = store.TaskDone
	test.store.UpdateBotTask(ctx, done)
	_, closed := test.service.Start(ctx, StartRequest{BotID: test.bot.ID, TaskID: done.ID, Text: "Again."})

	if again != errTaskHasThread || closed != errTaskClosed {
		t.Fatalf("expected both refused, got %v and %v", again, closed)
	}
}

func TestAThreadTurnEndingLeavesTheMainChatAsleep(t *testing.T) {
	test := newFixture(t)

	test.start(t, "Review PR #42")
	waitAllIdle(t, test.sessions, test.store, test.bot)

	if prompts := test.harness.promptsContaining(""); len(prompts) != 1 {
		t.Fatalf("expected only the thread's own turn, got %d prompts", len(prompts))
	}
}

func TestANewTurnLeavesTheTaskStatusToTheBot(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.TaskID)

	test.service.TurnStarted(ctx, started.SessionID)

	if state := test.state(t, started.TaskID); state != api.TaskDone {
		t.Fatalf("expected the task still done, got %s", state)
	}
}

func TestFinishingKeepsTheFolderAndPostsAFinishedLine(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	if err := test.service.Finish(ctx, started.TaskID); err != nil {
		t.Fatalf("finish: %v", err)
	}

	if state := test.state(t, started.TaskID); state != api.TaskDone {
		t.Fatalf("expected the task done, got %s", state)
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
	test.service.Finish(ctx, started.TaskID)

	if err := test.service.Finish(ctx, started.TaskID); err != ErrAlreadyFinished {
		t.Fatalf("expected ErrAlreadyFinished, got %v", err)
	}
}

func TestOnlyThreadsOfFinishedTasksCanBeCleanedUp(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	if _, err := test.service.CleanUp(ctx, test.bot.ID, started.TaskID); err == nil {
		t.Fatal("expected cleaning an open thread to be refused")
	}
	test.service.Finish(ctx, started.TaskID)
	closed, err := test.service.CleanUp(ctx, test.bot.ID, started.TaskID)
	if err != nil {
		t.Fatalf("clean up: %v", err)
	}

	if !test.thread(t, started.ID).Cleaned() || len(closed) != 0 || len(*test.commands) != 0 {
		t.Fatalf("expected the thread cleaned with nothing to run, got %v and %v", closed, *test.commands)
	}
}

func TestCleaningUpATaskClosesItsWorktreesAndForgetsThem(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Fix login")
	ctx := context.Background()
	if _, _, err := test.service.options.Worktrees.Open(ctx, test.bot.ID, started.TaskID, "irfnmzk/miko", "fix-login"); err != nil {
		t.Fatalf("open worktree: %v", err)
	}
	test.service.Finish(ctx, started.TaskID)

	closed, err := test.service.CleanUp(ctx, test.bot.ID, started.TaskID)

	if err != nil || len(closed) != 1 || closed[0].Worktree.Branch != "miko/fix-login" || !closed[0].BranchDeleted {
		t.Fatalf("expected the worktree closed, got %+v, %v", closed, err)
	}
	if left := test.service.options.Worktrees.Of(ctx, test.bot.ID, started.TaskID); len(left) != 0 {
		t.Fatalf("expected no worktrees left, got %v", left)
	}
	if len(*test.commands) != 2 || !strings.Contains((*test.commands)[1], " miko-close-worktree 'repos/miko.git' 'worktrees/"+started.TaskID+"/miko' 'miko/fix-login'") {
		t.Fatalf("expected the close script for the task's worktree, got %v", *test.commands)
	}
}

func TestATaskShowsItsWorktreesBranches(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Fix login")
	ctx := context.Background()
	test.service.options.Worktrees.Open(ctx, test.bot.ID, started.TaskID, "irfnmzk/miko", "fix-login")

	task, err := test.service.Task(ctx, started.TaskID)

	if err != nil || task.Thread == nil || len(task.Thread.Worktrees) != 1 {
		t.Fatalf("expected one worktree on the task, got %+v, %v", task.Thread, err)
	}
	if got := task.Thread.Worktrees[0]; got != (api.TaskWorktree{Repo: "miko", Branch: "miko/fix-login", Base: "origin/main"}) {
		t.Fatalf("unexpected worktree %+v", got)
	}
}

func TestTheEleventhOpenThreadIsRefused(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	for count := 0; count < maxOpenThreads; count++ {
		test.start(t, "Review PR #42")
	}

	_, err := test.service.Start(ctx, StartRequest{BotID: test.bot.ID, TaskID: test.addTask(t, "Fix login test").ID, Text: "Fix it."})

	if err != errTooManyThreads {
		t.Fatalf("expected the limit to refuse, got %v", err)
	}
}

func TestTheMainChatAndAThreadMessageEachOtherWithoutALimit(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	for round := 0; round < 12; round++ {
		if err := test.service.MessageFromMainChat(ctx, test.bot.ID, started.TaskID, "Check the docs too."); err != nil {
			t.Fatalf("message to the thread %d: %v", round, err)
		}
		if err := test.service.MessageFromThread(ctx, started.SessionID, "Checked."); err != nil {
			t.Fatalf("message to the main chat %d: %v", round, err)
		}
	}
}

func TestANoteFromAThreadWakesTheMainChatAndShowsALine(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	if err := test.service.MessageFromThread(ctx, started.SessionID, "Two fixes needed; start a deploy task after."); err != nil {
		t.Fatalf("message main chat: %v", err)
	}
	waitUntil(t, func() bool {
		return len(test.harness.promptsContaining("Message from your thread for [Review PR #42](task:"+started.TaskID+"):\nTwo fixes needed; start a deploy task after.")) == 1
	})
	test.waitIdle(t, test.bot.SessionID)
	events := test.mainChatThreadEvents(t)
	if events[len(events)-1] != "note" {
		t.Fatalf("expected a note line in the main chat, got %v", events)
	}
}

func TestTheMainChatCannotMessageTheThreadOfADoneTask(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.TaskID)

	if err := test.service.MessageFromMainChat(ctx, test.bot.ID, started.TaskID, "One more thing."); err != errThreadFinished {
		t.Fatalf("expected errThreadFinished, got %v", err)
	}
}

func TestANewTaskFromTheUserStartsWithTheirFirstMessageAndIsNamedAfterIt(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()

	_, empty := test.service.StartFromUser(ctx, test.bot.ID, "irfan", api.SendMessageRequest{Text: "  "})
	started, err := test.service.StartFromUser(ctx, test.bot.ID, "irfan", api.SendMessageRequest{Text: "Compare CI vendors for miko\nWe use GitHub Actions now."})
	if err != nil || empty != errFirstMessageEmpty {
		t.Fatalf("expected an empty message refused and the task started, got %v and %v", empty, err)
	}
	test.service.TurnStarted(ctx, started.Thread.SessionID)
	test.waitIdle(t, started.Thread.SessionID)

	if started.Title != "Compare CI vendors for miko" || test.thread(t, started.Thread.ID).Title != started.Title {
		t.Fatalf("expected the first line as title, got %+v", started)
	}
	if len(test.harness.promptsContaining("We use GitHub Actions now.")) != 1 {
		t.Fatal("expected the first message sent to the thread")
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

func TestTheThreadBlockKeepsTheTaskAsAnActiveSidechat(t *testing.T) {
	test := newFixture(t)
	thread := store.Thread{ID: "t7", BotID: test.bot.ID, TaskID: "a1b2c3d4", Title: "Review PR #42"}

	fresh := test.service.PromptBlock(context.Background(), thread, true)
	later := test.service.PromptBlock(context.Background(), thread, false)

	for _, want := range []string{"task a1b2c3d4", "Only your main chat or the user closes it", "ask_user", "Your main chat hears when you change your task's status or ask the user for something", "your handoff when the work is done, after setting review", "a blocker it can help with", "update_task", "open_worktree", "Never work in ~/repos", `file="pages/pricing-report.html"`, "Name files you make after this task", "active sidechat", "Show pages as ::miko-page lines, never file paths.", "Never link this task from inside it", "Review is a progress checkpoint"} {
		if !strings.Contains(fresh, want) {
			t.Fatalf("expected the first thread block to mention %q, got %q", want, fresh)
		}
	}
	if strings.Contains(fresh, "%!") || strings.Contains(fresh, "threads/") {
		t.Fatalf("unexpected first thread block %q", fresh)
	}
	for _, want := range []string{"active sidechat", "handoff when work is ready for review", "open_worktree", "name files after this task", "update_task (review when work is ready for review", "never link this task from inside it"} {
		if !strings.Contains(later, want) || strings.Contains(later, "%!") {
			t.Fatalf("expected the later thread block to mention %q, got %q", want, later)
		}
	}
}

func TestATodoTaskGetsItsThreadOnlyWithTheUsersFirstMessage(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	task := test.addTask(t, "Compare CI vendors")
	task.Notes = "GitHub Actions bills too much."
	test.store.UpdateBotTask(ctx, task)

	_, empty := test.service.OpenForTask(ctx, task.ID, "irfan", api.SendMessageRequest{})
	threads, _ := test.store.ThreadsOfBot(ctx, test.bot.ID)
	if empty != errFirstMessageEmpty || len(threads) != 0 {
		t.Fatalf("expected no thread without a message, got %v and %d threads", empty, len(threads))
	}

	opened, err := test.service.OpenForTask(ctx, task.ID, "irfan", api.SendMessageRequest{Text: "Start with the pricing pages."})
	if err != nil || opened.Thread == nil {
		t.Fatalf("expected a thread for the task, got %+v and %v", opened, err)
	}
	test.waitIdle(t, opened.Thread.SessionID)

	if len(test.harness.promptsContaining("Start with the pricing pages.")) != 1 {
		t.Fatal("expected the first message sent to the thread")
	}
	thread := test.thread(t, opened.Thread.ID)
	if block := test.service.PromptBlock(ctx, thread, true); !strings.Contains(block, "GitHub Actions bills too much.") {
		t.Fatalf("expected the task's notes in the first thread block, got %q", block)
	}
}

func TestReopeningADoneTaskLeavesItWorking(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.Finish(ctx, started.TaskID)

	if err := test.service.Reopen(ctx, started.TaskID); err != nil {
		t.Fatalf("reopen: %v", err)
	}

	if state := test.state(t, started.TaskID); state != api.TaskWorking {
		t.Fatalf("expected the task working, got %s", state)
	}
}

func TestReopeningADoneTaskWithoutAThreadMakesItTodo(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	task := test.addTask(t, "Renew the domain")
	test.service.Finish(ctx, task.ID)

	test.service.Reopen(ctx, task.ID)

	if state := test.state(t, task.ID); state != api.TaskTodo {
		t.Fatalf("expected the task back to todo, got %s", state)
	}
}

func TestReadingAThreadShowsItsRequestRepliesAndMessagesFromTheMainChat(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.service.MessageFromMainChat(ctx, test.bot.ID, started.TaskID, "Check the docs too.")
	test.waitIdle(t, started.SessionID)

	read, err := test.service.Read(ctx, test.bot.ID, started.TaskID, "")
	if err != nil {
		t.Fatalf("read thread: %v", err)
	}

	for _, want := range []string{"task " + started.TaskID, "not working right now", "Request: Review PR #42 in miko.", "Thread: On it.", "From the main chat: Check the docs too.", "end of the thread"} {
		if !strings.Contains(read, want) {
			t.Fatalf("expected the thread read to mention %q, got %q", want, read)
		}
	}
}

func TestReadingAThreadRefusesACursorItDidNotGive(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")

	if _, err := test.service.Read(context.Background(), test.bot.ID, started.TaskID, "999"); err != errBadCursor {
		t.Fatalf("expected errBadCursor, got %v", err)
	}
}

func TestTheLatestPagePointsBackToTheStartAndTheCursorsWalkEveryLineOnce(t *testing.T) {
	lines := make([]string, 7)
	for index := range lines {
		lines[index] = strings.Repeat(string(rune('a'+index)), 5000)
	}

	latest, _ := pageOf(lines, "")
	if latest.start != 4 || latest.end != 7 || !strings.Contains(pageFooter(latest, len(lines), true), `cursor "0"`) {
		t.Fatalf("expected the last three lines and a cursor to the start, got %+v", latest)
	}
	seen := 0
	cursor := "0"
	for {
		selected, err := pageOf(lines, cursor)
		if err != nil {
			t.Fatalf("page at %s: %v", cursor, err)
		}
		if selected.start != seen {
			t.Fatalf("expected the page to start at %d, got %+v", seen, selected)
		}
		seen = selected.end
		if seen == len(lines) {
			break
		}
		cursor = strconv.Itoa(seen)
	}
}

func TestAnIdleThreadInReviewShowsReady(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	test.waitIdle(t, started.SessionID)
	task, _ := test.store.BotTask(ctx, started.TaskID)
	test.service.setStatus(ctx, &task, store.TaskReview)

	if state := test.state(t, started.TaskID); state != api.TaskReview {
		t.Fatalf("expected the task ready for review, got %s", state)
	}
}

func TestANoteFromAThreadLeavesTheTaskAsItWas(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()

	test.service.MessageFromThread(ctx, started.SessionID, "Report is in threads/x/report.html.")
	test.waitIdle(t, test.bot.SessionID)
	test.waitIdle(t, started.SessionID)

	if state := test.state(t, started.TaskID); state != api.TaskWorking {
		t.Fatalf("expected the task still working, got %s", state)
	}
}

func waitUntil(t *testing.T, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWhatTheUserDoesToATaskReachesTheMainChatQuietly(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Review PR #42")
	ctx := context.Background()
	prompts := len(test.harness.promptsContaining(""))

	if err := test.service.Finish(ctx, started.TaskID); err != nil {
		t.Fatalf("finish: %v", err)
	}

	notes := test.service.options.Inbox.TakeNotes(test.bot.ID)
	if len(notes) != 1 || notes[0] != "The user marked [Review PR #42](task:"+started.TaskID+") done." {
		t.Fatalf("expected a quiet note, got %v", notes)
	}
	time.Sleep(20 * time.Millisecond)
	if len(test.harness.promptsContaining("")) != prompts {
		t.Fatal("a user action must not wake the main chat")
	}
}
