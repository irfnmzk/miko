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

func startThreadThroughTools(t *testing.T, test fixture, botID string) (mcp.Result, error) {
	t.Helper()
	arguments, _ := json.Marshal(map[string]string{"title": "Review PR #42", "request": "Review PR #42 in miko."})
	return toolsOf(t, test, toolOwner{botID: botID}).Call(context.Background(), "start_thread", arguments)
}

func startedThread(t *testing.T, test fixture, botID string) store.Thread {
	t.Helper()
	ctx := context.Background()
	test.store.SaveThreadSettings(ctx, botID, store.ThreadSettings{AskFirst: false, MaxOpen: 3, CloseReadyDays: 7})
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

func TestTheMainChatManagesThreadsAndAThreadOnlyNotesItsMainChat(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	main := toolNames(toolsOf(t, test, toolOwner{botID: created.ID}))
	inThread := toolNames(toolsOf(t, test, toolOwner{botID: created.ID, threadID: started.ID}))

	if !main["start_thread"] || !main["clean_up_thread"] || main["ready_for_review"] || main["message_main_chat"] {
		t.Fatalf("unexpected main chat tools %v", main)
	}
	if inThread["ready_for_review"] || !inThread["message_main_chat"] || inThread["start_thread"] || inThread["message_thread"] {
		t.Fatalf("unexpected thread tools %v", inThread)
	}
}

func TestWithAskFirstOnStartingAThreadShowsAOneLineCard(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	ctx := context.Background()
	test.store.SaveThreadSettings(ctx, created.ID, store.ThreadSettings{AskFirst: true, MaxOpen: 3, CloseReadyDays: 7})

	if _, err := startThreadThroughTools(t, test, created.ID); err != nil {
		t.Fatalf("start thread: %v", err)
	}

	threads, _ := test.store.ThreadsOfBot(ctx, created.ID)
	if len(threads) != 0 {
		t.Fatalf("expected no thread before the user allows it, got %d", len(threads))
	}
	listed := items(t, test, created.SessionID)
	card := listed[len(listed)-1]
	if card.Kind != api.ItemApproval || card.Text != "Start thread: Review PR #42" {
		t.Fatalf("expected a one-line approval card, got %+v", card)
	}
	reply := test.bots.RunApprovedToolCall(ctx, created.ID, session.HeldToolCall{Tool: "start_thread", Arguments: json.RawMessage(`{"title": "Review PR #42", "request": "Review PR #42 in miko."}`)})
	threads, _ = test.store.ThreadsOfBot(ctx, created.ID)
	if len(threads) != 1 || !strings.HasPrefix(reply, "Started thread Review PR #42") {
		t.Fatalf("expected the allowed thread to start, got %d threads and %q", len(threads), reply)
	}
	waitIdle(t, test, threads[0].SessionID)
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

func TestAThreadCannotChangeTheBotsJobOrSoul(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)
	tools := toolsOf(t, test, toolOwner{botID: created.ID, threadID: started.ID})
	ctx := context.Background()

	_, jobErr := tools.Call(ctx, "set_job", json.RawMessage(`{"job": "Review every PR"}`))
	soulArguments := json.RawMessage(`{"target": "soul", "operations": [{"action": "replace", "content": "Grumpy."}]}`)
	_, soulErr := tools.Call(ctx, "memory", soulArguments)

	if jobErr == nil || soulErr == nil || !strings.Contains(jobErr.Error(), "propose the change") {
		t.Fatalf("expected both refused, got %v and %v", jobErr, soulErr)
	}
}

func TestAThreadTurnGetsItsThreadBlock(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)

	started := startedThread(t, test, created.ID)

	prompt := test.harness.lastPrompt()
	if !strings.Contains(prompt, "<miko_thread>") || !strings.Contains(prompt, "/threads/"+started.ID) || !strings.Contains(prompt, "Review PR #42 in miko.") {
		t.Fatalf("expected the thread block and request, got %q", prompt)
	}
}

func TestABotStartsAThreadOnItsOwnByDefault(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)

	if _, err := startThreadThroughTools(t, test, created.ID); err != nil {
		t.Fatalf("start thread: %v", err)
	}

	threads, _ := test.store.ThreadsOfBot(context.Background(), created.ID)
	if len(threads) != 1 {
		t.Fatalf("expected the thread started without a card, got %d threads", len(threads))
	}
	for _, item := range items(t, test, created.SessionID) {
		if item.Kind == api.ItemApproval {
			t.Fatal("expected no approval card")
		}
	}
	waitIdle(t, test, threads[0].SessionID)
}
