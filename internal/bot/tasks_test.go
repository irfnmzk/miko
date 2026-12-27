package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
)

func addTask(t *testing.T, test fixture, botID string, title string) string {
	t.Helper()
	reply, err := callTool(t, test, botID, "add_task", map[string]any{"title": title, "notes": "asked by the user"})
	if err != nil {
		t.Fatalf("add task: %v", err)
	}
	id, _, _ := strings.Cut(strings.TrimPrefix(reply.Text, "Added task "), ":")
	return id
}

func TestANewSessionShowsTheBotItsOpenTasks(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	addTask(t, test, created.ID, "Compare Linear and Jira pricing")
	startNewSession(test, created.ID)

	sendMessage(t, test, created.SessionID, "any news?")

	if !strings.Contains(test.harness.lastPrompt(), "Your open tasks:\n- [Compare Linear and Jira pricing](task:") || !strings.Contains(test.harness.lastPrompt(), ") (todo)") {
		t.Fatalf("expected the open task in the prompt:\n%s", test.harness.lastPrompt())
	}
}

func TestAFinishedTaskLeavesThePrompt(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	id := addTask(t, test, created.ID, "Book the venue")

	if _, err := callTool(t, test, created.ID, "update_task", map[string]any{"id": id, "status": "done"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	sendMessage(t, test, created.SessionID, "anything open?")

	if strings.Contains(test.harness.lastPrompt(), "Book the venue") {
		t.Fatal("a done task should not be shown")
	}
}

func TestOnlyABlockedTaskTakesAWakeTimeInTheFuture(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	id := addTask(t, test, created.ID, "Check the deploy")

	_, openWithTime := callTool(t, test, created.ID, "update_task", map[string]any{"id": id, "until": "2099-01-01T10:00"})
	_, pastTime := callTool(t, test, created.ID, "update_task", map[string]any{"id": id, "status": "blocked", "until": "2001-01-01T10:00"})
	_, valid := callTool(t, test, created.ID, "update_task", map[string]any{"id": id, "status": "blocked", "notes": "waiting for CI", "until": "2099-01-01T10:00"})

	if openWithTime == nil || pastTime == nil || valid != nil {
		t.Fatalf("expected only the future blocked time to pass: %v, %v, %v", openWithTime, pastTime, valid)
	}
}

func TestADueBlockedTaskWakesTheBotOnce(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	id := addTask(t, test, created.ID, "Check the deploy")
	callTool(t, test, created.ID, "update_task", map[string]any{"id": id, "status": "blocked", "notes": "waiting for CI", "until": "2099-01-01T10:00"})
	later := time.Date(2099, 1, 1, 11, 0, 0, 0, time.Local)
	test.bots.options.Now = func() time.Time { return later }
	before := promptCount(test)

	test.bots.WakeDueTasks(context.Background())
	waitIdle(t, test, created.SessionID)
	test.bots.WakeDueTasks(context.Background())
	waitIdle(t, test, created.SessionID)

	if promptCount(test) != before+1 || !strings.Contains(test.harness.lastPrompt(), "due for a check") {
		t.Fatalf("expected one wake-up turn, got %d new prompts", promptCount(test)-before)
	}
}

func TestAnApprovalCardWaitsInTheBotsChatAndTheAnswerWakesIt(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	reply, err := callTool(t, test, created.ID, "request_approval", map[string]any{"action": "Send the invoice to ana@example.com"})

	if err != nil || !strings.Contains(reply.Text, "End your turn") {
		t.Fatalf("unexpected reply %q, %v", reply.Text, err)
	}
	card := lastItemOfKind(t, test, created.SessionID, api.ItemApproval)
	if card.Card.State != api.CardPending || card.Text != "Send the invoice to ana@example.com" {
		t.Fatalf("expected a pending card, got %+v", card.Card)
	}
	bot, _ := test.store.Bot(context.Background(), created.ID)
	if !test.bots.toAPI(context.Background(), bot).NeedsYou {
		t.Fatal("expected the bot to need the user while the card waits")
	}

	if _, err := test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "allow"); err != nil {
		t.Fatalf("answer: %v", err)
	}
	waitIdle(t, test, created.SessionID)

	if !strings.Contains(test.harness.lastPrompt(), "The user allowed: Send the invoice to ana@example.com") {
		t.Fatalf("expected the answer in the next turn:\n%s", test.harness.lastPrompt())
	}
	if test.bots.toAPI(context.Background(), bot).NeedsYou {
		t.Fatal("an answered card should not need the user")
	}
}

func TestAQuestionCardTakesAWrittenAnswer(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	callTool(t, test, created.ID, "ask_user", map[string]any{"question": "Which plan?", "choices": []string{"Pro", " ", "Team"}})
	card := lastItemOfKind(t, test, created.SessionID, api.ItemQuestion)

	_, empty := test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "  ")
	_, answered := test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "Team, yearly")
	_, again := test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "Pro")
	waitIdle(t, test, created.SessionID)

	if len(card.Card.Choices) != 2 || empty == nil || answered != nil || again == nil {
		t.Fatalf("unexpected card flow: %v %v %v %v", card.Card.Choices, empty, answered, again)
	}
	if !strings.Contains(test.harness.lastPrompt(), "They answered: Team, yearly") {
		t.Fatalf("expected the written answer:\n%s", test.harness.lastPrompt())
	}
}

func TestALongCardIsSentBackToBeShortened(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	_, long := callTool(t, test, created.ID, "request_approval", map[string]any{"action": strings.Repeat("send the report ", 10)})
	_, wordy := callTool(t, test, created.ID, "ask_user", map[string]any{"question": "Which plan?", "choices": []string{"the professional plan billed every single month"}})
	_, many := callTool(t, test, created.ID, "ask_user", map[string]any{"question": "Which day?", "choices": []string{"Mon", "Tue", "Wed", "Thu", "Fri"}})

	if long == nil || !strings.Contains(long.Error(), "at a glance") || wordy == nil || many == nil {
		t.Fatalf("expected long cards refused: %v, %v, %v", long, wordy, many)
	}
}

func TestTheSessionBlockTellsTheBotWhenToAsk(t *testing.T) {
	block := sessionBlock(promptInput{Name: "Miko", Now: time.Now(), Trigger: "user"})
	for _, rule := range []string{"request_approval", "paying for anything", "sending anything outside", "ask_user", "Cards do not expire", "Your open tasks:\n(none)", "under 15 words", "text messaging app"} {
		if !strings.Contains(block, rule) {
			t.Fatalf("expected the rules to mention %q", rule)
		}
	}
}

func sendMessage(t *testing.T, test fixture, sessionID string, text string) {
	t.Helper()
	if _, err := test.sessions.SendMessage(context.Background(), sessionID, api.SendMessageRequest{Text: text}); err != nil {
		t.Fatalf("send: %v", err)
	}
	waitIdle(t, test, sessionID)
}

func lastItemOfKind(t *testing.T, test fixture, sessionID string, kind api.ItemKind) api.Item {
	t.Helper()
	all := items(t, test, sessionID)
	for index := len(all) - 1; index >= 0; index-- {
		if all[index].Kind == kind {
			return all[index]
		}
	}
	t.Fatalf("no %s item", kind)
	return api.Item{}
}

func promptCount(test fixture) int {
	test.harness.mutex.Lock()
	defer test.harness.mutex.Unlock()
	return len(test.harness.prompts)
}

func TestEveryTurnRemindsTheBotToTextHelpfully(t *testing.T) {
	block := turnBlock(promptInput{Name: "Miko", Now: time.Now(), Trigger: "user"}, false)

	if !strings.Contains(block, "never only a confirmation") {
		t.Fatalf("expected the turn block to remind the bot to text helpfully, got %q", block)
	}
}
