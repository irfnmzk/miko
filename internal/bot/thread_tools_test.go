package bot

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/session"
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

func proposeThreadThroughTools(t *testing.T, test fixture, botID string) (mcp.Result, error) {
	t.Helper()
	arguments, _ := json.Marshal(map[string]string{"title": "Review PR #42", "request": "Review PR #42 in miko."})
	return toolsOf(t, test, toolOwner{botID: botID}).Call(context.Background(), "propose_thread", arguments)
}

func startedThread(t *testing.T, test fixture, botID string) store.Thread {
	t.Helper()
	ctx := context.Background()
	if _, err := proposeThreadThroughTools(t, test, botID); err != nil {
		t.Fatalf("propose thread: %v", err)
	}
	tasks, _ := test.store.OpenBotTasks(ctx, botID)
	arguments, _ := json.Marshal(map[string]string{"task": tasks[0].ID, "request": "Review PR #42 in miko."})
	test.bots.RunApprovedToolCall(ctx, botID, session.HeldToolCall{Tool: startTaskThreadTool, Arguments: arguments})
	threads, _ := test.store.ThreadsOfBot(ctx, botID)
	if len(threads) != 1 {
		t.Fatalf("expected one thread, got %d", len(threads))
	}
	waitIdle(t, test, threads[0].SessionID)
	return threads[0]
}

func TestTheMainChatManagesThreadsAndAThreadOnlyNotesItsMainChatAndNeverFinishesItsTask(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	main := toolNames(toolsOf(t, test, toolOwner{botID: created.ID}))
	inThread := toolNames(toolsOf(t, test, toolOwner{botID: created.ID, threadID: started.ID}))

	if !main["propose_thread"] || !main["clean_up_thread"] || !main["add_task"] || main["message_main_chat"] {
		t.Fatalf("unexpected main chat tools %v", main)
	}
	if !inThread["message_main_chat"] || inThread["complete_task"] || inThread["propose_thread"] || inThread["message_thread"] || inThread["add_task"] || inThread["update_task"] {
		t.Fatalf("unexpected thread tools %v", inThread)
	}
}

func TestProposingAThreadAddsATodoTaskAndAYesCard(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	ctx := context.Background()

	if _, err := proposeThreadThroughTools(t, test, created.ID); err != nil {
		t.Fatalf("propose thread: %v", err)
	}

	threads, _ := test.store.ThreadsOfBot(ctx, created.ID)
	tasks, _ := test.store.OpenBotTasks(ctx, created.ID)
	if len(threads) != 0 || len(tasks) != 1 || tasks[0].Title != "Review PR #42" {
		t.Fatalf("expected one todo task and no thread yet, got %d threads and %+v", len(threads), tasks)
	}
	card := lastItemOfKind(t, test, created.SessionID, api.ItemApproval)
	if card.Text != "Do task Review PR #42 in a new thread?" || card.Card == nil || !card.Card.Proposal {
		t.Fatalf("expected a one-line proposal card, got %+v", card)
	}
	reply := test.bots.RunApprovedToolCall(ctx, created.ID, session.HeldToolCall{Tool: startTaskThreadTool, Arguments: json.RawMessage(`{"task": "` + tasks[0].ID + `", "request": "Review PR #42 in miko."}`)})
	threads, _ = test.store.ThreadsOfBot(ctx, created.ID)
	if len(threads) != 1 || threads[0].TaskID != tasks[0].ID || !strings.HasPrefix(reply, "Started a thread for task "+tasks[0].ID) {
		t.Fatalf("expected the allowed thread to start for the task, got %d threads and %q", len(threads), reply)
	}
	waitIdle(t, test, threads[0].SessionID)
}

func TestWritingInsteadOfTappingYesClosesTheProposal(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	if _, err := proposeThreadThroughTools(t, test, created.ID); err != nil {
		t.Fatalf("propose thread: %v", err)
	}

	sendMessage(t, test, created.SessionID, "no, just do it here")

	card := lastItemOfKind(t, test, created.SessionID, api.ItemApproval)
	if card.Card.State != api.CardSkipped {
		t.Fatalf("expected the proposal skipped, got %s", card.Card.State)
	}
	if threads, _ := test.store.ThreadsOfBot(context.Background(), created.ID); len(threads) != 0 {
		t.Fatalf("expected no thread, got %d", len(threads))
	}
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

func TestTheBotWritesTheProposalQuestionAndALongOneIsRefused(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	tools := toolsOf(t, test, toolOwner{botID: created.ID})
	ctx := context.Background()

	long, _ := json.Marshal(map[string]string{"title": "Riset", "question": strings.Repeat("panjang ", 20), "request": "Riset Reza Arap."})
	_, refused := tools.Call(ctx, "propose_thread", long)
	arguments, _ := json.Marshal(map[string]string{"title": "Riset Reza Arap", "question": "Riset Reza Arap di thread baru?", "request": "Riset Reza Arap."})
	_, err := tools.Call(ctx, "propose_thread", arguments)

	if refused == nil || err != nil {
		t.Fatalf("expected the long question refused and the short one posted, got %v and %v", refused, err)
	}
	if card := lastItemOfKind(t, test, created.SessionID, api.ItemApproval); card.Text != "Riset Reza Arap di thread baru?" {
		t.Fatalf("expected the bot's question on the card, got %q", card.Text)
	}
}
