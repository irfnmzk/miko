package bot

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
)

func newThreadFixture(t *testing.T) fixture {
	t.Helper()
	test := newFixture(t)
	test.bots.options.Threads = thread.NewService(thread.Options{
		Store:     test.store,
		Sessions:  test.sessions,
		Publisher: nopPublisher{},
		Home:      test.bots.WorkingHome,
		RunInHome: func(context.Context, string, string) (string, error) { return "", nil },
	})
	return test
}

func toolsOf(t *testing.T, test fixture, owner toolOwner) mcp.Toolbox {
	t.Helper()
	token := strings.TrimPrefix(test.bots.toolServerFor(owner).Headers[0].Value, "Bearer ")
	tools, found := test.bots.ResolveTools(token)
	if !found {
		t.Fatal("token did not resolve")
	}
	return tools
}

func toolNames(tools mcp.Toolbox) map[string]bool {
	names := map[string]bool{}
	for _, tool := range tools.Tools() {
		names[tool.Name] = true
	}
	return names
}

func startThreadThroughTools(t *testing.T, test fixture, botID string) (mcp.Result, error) {
	t.Helper()
	arguments, _ := json.Marshal(map[string]string{"title": "Review PR #42", "request": "Review PR #42 in miko."})
	return toolsOf(t, test, toolOwner{botID: botID}).Call(context.Background(), "start_thread", arguments)
}

func startedThread(t *testing.T, test fixture, botID string) store.Thread {
	t.Helper()
	ctx := context.Background()
	if _, err := startThreadThroughTools(t, test, botID); err != nil {
		t.Fatalf("start thread: %v", err)
	}
	threads, _ := test.store.ThreadsOfBot(ctx, botID)
	if len(threads) != 1 {
		t.Fatalf("expected one thread, got %d", len(threads))
	}
	waitIdle(t, test, threads[0].SessionID)
	return threads[0]
}

func TestTheMainChatManagesThreadsAndAThreadMessagesItsMainChatAndSetsItsOwnTask(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	main := toolNames(toolsOf(t, test, toolOwner{botID: created.ID}))
	inThread := toolNames(toolsOf(t, test, toolOwner{botID: created.ID, threadID: started.ID}))

	if !main["start_thread"] || !main["clean_up_thread"] || !main["add_task"] || main["message_main_chat"] {
		t.Fatalf("unexpected main chat tools %v", main)
	}
	if !inThread["message_main_chat"] || !inThread["update_task"] || inThread["start_thread"] || inThread["message_thread"] || inThread["add_task"] {
		t.Fatalf("unexpected thread tools %v", inThread)
	}
}

func TestStartingAThreadWithATitleAddsItsTaskAndStartsAtOnceWithoutACard(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	ctx := context.Background()

	result, err := startThreadThroughTools(t, test, created.ID)
	if err != nil {
		t.Fatalf("start thread: %v", err)
	}

	threads, _ := test.store.ThreadsOfBot(ctx, created.ID)
	tasks, _ := test.store.OpenBotTasks(ctx, created.ID)
	if len(threads) != 1 || len(tasks) != 1 || threads[0].TaskID != tasks[0].ID || tasks[0].Title != "Review PR #42" {
		t.Fatalf("expected one task running in one thread, got %d threads and %+v", len(threads), tasks)
	}
	if !strings.HasPrefix(result.Text, "Started a thread for task "+tasks[0].ID) {
		t.Fatalf("expected the started reply, got %q", result.Text)
	}
	if items, _ := test.sessions.Items(ctx, created.SessionID); hasCard(items) {
		t.Fatal("expected no card in the main chat")
	}
	waitIdle(t, test, threads[0].SessionID)
}

func hasCard(items []api.Item) bool {
	for _, item := range items {
		if item.Card != nil {
			return true
		}
	}
	return false
}

func TestMarkingAThreadTaskDoneInTheMainChatFinishesItsThread(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	if _, err := callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "done"}); err != nil {
		t.Fatalf("update task: %v", err)
	}

	var finished bool
	for _, item := range items(t, test, created.SessionID) {
		finished = finished || (item.Thread != nil && item.Thread.Event == api.ThreadEventFinished)
	}
	if !finished {
		t.Fatal("expected a finished line in the main chat")
	}
}

func TestACardFromAThreadStaysInTheThread(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)
	tools := toolsOf(t, test, toolOwner{botID: created.ID, threadID: started.ID})

	arguments, _ := json.Marshal(map[string]any{"question": "Which branch?", "choices": []string{"main", "dev"}})
	if _, err := tools.Call(context.Background(), "ask_user", arguments); err != nil {
		t.Fatalf("ask user: %v", err)
	}

	listed := items(t, test, started.SessionID)
	if card := listed[len(listed)-1]; card.Kind != api.ItemQuestion || card.Text != "Which branch?" {
		t.Fatalf("expected the question in the thread, got %+v", card)
	}
	for _, item := range items(t, test, created.SessionID) {
		if item.Kind == api.ItemQuestion {
			t.Fatal("expected no question in the main chat")
		}
	}
}

func TestAThreadCannotChangeTheBotsJobOrSoulOrTaskList(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)
	tools := toolsOf(t, test, toolOwner{botID: created.ID, threadID: started.ID})
	ctx := context.Background()

	_, jobErr := tools.Call(ctx, "set_job", json.RawMessage(`{"job": "Review every PR"}`))
	soulArguments := json.RawMessage(`{"target": "soul", "operations": [{"action": "replace", "content": "Grumpy."}]}`)
	_, soulErr := tools.Call(ctx, "memory", soulArguments)
	_, taskErr := tools.Call(ctx, "add_task", json.RawMessage(`{"title": "Another thing"}`))

	if jobErr == nil || soulErr == nil || taskErr == nil || !strings.Contains(jobErr.Error(), "propose the change") {
		t.Fatalf("expected all refused, got %v, %v and %v", jobErr, soulErr, taskErr)
	}
}

func TestAThreadTurnGetsItsThreadBlock(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)

	started := startedThread(t, test, created.ID)

	prompts := test.harness.promptsContaining("<miko_thread>")
	if len(prompts) == 0 || !strings.Contains(prompts[0], "/threads/"+started.ID) || !strings.Contains(prompts[0], "Review PR #42 in miko.") {
		t.Fatalf("expected the thread block and request, got %v", prompts)
	}
}

func callAs(t *testing.T, test fixture, owner toolOwner, name string, arguments map[string]any) (mcp.Result, error) {
	t.Helper()
	encoded, _ := json.Marshal(arguments)
	return toolsOf(t, test, owner).Call(context.Background(), name, encoded)
}

func TestAThreadSetsItsOwnTaskButOnlyTheMainChatClosesIt(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)
	owner := toolOwner{botID: created.ID, threadID: started.ID}
	ctx := context.Background()

	if _, err := callAs(t, test, owner, "update_task", map[string]any{"status": "review"}); err != nil {
		t.Fatalf("set review: %v", err)
	}
	if task, _ := test.store.BotTask(ctx, started.TaskID); task.Status != store.TaskReview {
		t.Fatalf("expected review, got %s", task.Status)
	}
	if _, err := callAs(t, test, owner, "update_task", map[string]any{"status": "done"}); err == nil {
		t.Fatal("expected a thread to be refused closing its task")
	}
	callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "done"})
	if _, err := callAs(t, test, owner, "update_task", map[string]any{"status": "working"}); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if task, _ := test.store.BotTask(ctx, started.TaskID); task.Status != store.TaskWorking {
		t.Fatalf("expected the thread to reopen its own task, got %s", task.Status)
	}
}

func TestARoutineRunReachesTheMainChatOnlyThroughMessageMainChat(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	ctx := context.Background()
	chat, _ := test.store.Session(ctx, created.SessionID)
	run, err := test.sessions.CreateRunSession(ctx, chat, "Routine: Digest")
	if err != nil {
		t.Fatalf("run session: %v", err)
	}
	test.store.CreateRoutine(ctx, store.Routine{ID: "r1", BotID: created.ID, Name: "Digest", Instructions: "Sum up the day.", Schedule: `{"daily":"08:00"}`})
	test.store.CreateRun(ctx, store.RoutineRun{ID: "run1", RoutineID: "r1", BotID: created.ID, RoutineName: "Digest", SessionID: run.ID, Status: store.RunRunning})
	owner := toolOwner{botID: created.ID, runSessionID: run.ID}

	if !toolNames(toolsOf(t, test, owner))["message_main_chat"] {
		t.Fatal("expected message_main_chat in a routine run")
	}
	if _, err := callAs(t, test, owner, "message_main_chat", map[string]any{"text": "Three PRs wait for your review."}); err != nil {
		t.Fatalf("message main chat: %v", err)
	}
	waitIdle(t, test, created.SessionID)

	if len(test.harness.promptsContaining("Message from your routine \"Digest\", which ran on its own:\nThree PRs wait for your review.")) != 1 {
		t.Fatal("expected the main chat woken with the message")
	}
	noticed := false
	for _, item := range items(t, test, created.SessionID) {
		noticed = noticed || (item.Kind == api.ItemNotice && item.Text == "Your routine Digest sent a message.")
	}
	if !noticed {
		t.Fatal("expected a line in the main chat")
	}
	if reported, _ := test.store.RunOfSession(ctx, run.ID); !reported.Reported {
		t.Fatal("expected the run marked as reported")
	}
}

func TestMessageMainChatIsRefusedOutsideThreadsAndRuns(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	if _, err := callAs(t, test, toolOwner{botID: created.ID, runSessionID: "not-a-run"}, "message_main_chat", map[string]any{"text": "hi"}); err == nil {
		t.Fatal("expected a refusal in a session that is not a run")
	}
}

func TestTheBotCanReadABuiltInSkillThroughItsTools(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	result, err := callTool(t, test, created.ID, "read_miko_skill", map[string]any{"name": "miko-pages"})

	if err != nil || !strings.Contains(result.Text, "::miko-page") {
		t.Fatalf("expected the pages skill, got %q, %v", result.Text, err)
	}
}
