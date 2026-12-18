package bot

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func sendAndWait(t *testing.T, test fixture, sessionID string, text string) {
	t.Helper()
	if _, err := test.sessions.SendMessage(context.Background(), sessionID, api.SendMessageRequest{Text: text}); err != nil {
		t.Fatalf("send: %v", err)
	}
	waitIdle(t, test, sessionID)
}

func waitForCountedTurn(t *testing.T, test fixture, botID string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if state, _ := test.store.BotReview(context.Background(), botID); state.PendingTurns > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the turn was not counted")
}

func reviewSession(t *testing.T, test fixture) (api.Session, bool) {
	t.Helper()
	sessions, err := test.sessions.SessionsOf(context.Background(), "")
	if err != nil {
		t.Fatalf("sessions: %v", err)
	}
	for _, candidate := range sessions {
		if candidate.Title == "Learning review" {
			return candidate, true
		}
	}
	return api.Session{}, false
}

func waitForReviewPrompt(t *testing.T, test fixture, marker string) string {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if prompt := test.harness.lastPrompt(); strings.Contains(prompt, marker) {
			return prompt
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no prompt with %s was sent", marker)
	return ""
}

func waitForReview(t *testing.T, test fixture) api.Session {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if found, ok := reviewSession(t, test); ok {
			waitIdle(t, test, found.ID)
			return found
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no learning review started")
	return api.Session{}
}

func TestTheSessionBlockCarriesSoulUserMemoryAndSkills(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	home := test.bots.homeOf(created.ID)
	if _, err := callTool(t, test, created.ID, "memory", map[string]any{"target": "soul", "operations": []map[string]any{{"action": "replace", "content": "Dry humour, straight answers."}}}); err != nil {
		t.Fatalf("soul: %v", err)
	}
	os.MkdirAll(filepath.Join(home, "skills", "check-disk"), 0o755)
	os.WriteFile(filepath.Join(home, "skills", "check-disk", "SKILL.md"), []byte("---\nname: check-disk\ndescription: Use when disk space is asked\n---\nRun df -h"), 0o600)
	if _, err := callTool(t, test, created.ID, "memory", map[string]any{"target": "user", "operations": []map[string]any{{"action": "add", "content": "User prefers replies under two lines"}}}); err != nil {
		t.Fatalf("memory tool: %v", err)
	}
	test.bots.mutex.Lock()
	delete(test.bots.injected, created.ID)
	test.bots.mutex.Unlock()

	sendAndWait(t, test, created.SessionID, "hello")

	prompt := test.harness.lastPrompt()
	for _, part := range []string{"Dry humour, straight answers.", "About the user (", "User prefers replies under two lines", "Memory (", "- check-disk: Use when disk space is asked"} {
		if !strings.Contains(prompt, part) {
			t.Fatalf("expected %q in the session block:\n%s", part, prompt)
		}
	}
	if strings.Index(prompt, "Dry humour") > strings.Index(prompt, "About the user") {
		t.Fatal("expected the soul before the user profile")
	}
}

func TestTheMemoryToolSavesEntriesAndReportsTheGauge(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	reply, err := callTool(t, test, created.ID, "memory", map[string]any{"target": "memory", "operations": []map[string]any{
		{"action": "add", "content": "The homelab runs Proxmox"},
		{"action": "add", "content": "Backups run at 02:00"},
	}})

	saved, _ := test.bots.Memory(context.Background(), created.ID)
	if err != nil || !strings.Contains(reply.Text, "of 4000 characters") {
		t.Fatalf("unexpected reply %v, %v", reply, err)
	}
	if saved.Text != "The homelab runs Proxmox\n§\nBackups run at 02:00" {
		t.Fatalf("unexpected memory %q", saved.Text)
	}
}

func TestTheSoulIsReplacedWholeAndKeptUnderItsLimit(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	_, tooLong := callTool(t, test, created.ID, "memory", map[string]any{"target": "soul", "operations": []map[string]any{{"action": "replace", "content": strings.Repeat("a", soulCharLimit+1)}}})
	_, notReplace := callTool(t, test, created.ID, "memory", map[string]any{"target": "soul", "operations": []map[string]any{{"action": "add", "content": "Warm"}}})
	reply, err := callTool(t, test, created.ID, "memory", map[string]any{"target": "soul", "operations": []map[string]any{{"action": "replace", "content": "Warm and direct."}}})

	if tooLong == nil || notReplace == nil || err != nil || !strings.Contains(reply.Text, "Saved.") {
		t.Fatalf("unexpected results %v, %v, %v %v", tooLong, notReplace, reply, err)
	}
	if soul := test.bots.soulSection(context.Background(), created.ID); !strings.Contains(soul, "Warm and direct.") {
		t.Fatalf("expected the new soul, got %q", soul)
	}
}

func TestTenUserTurnsInTheBotChatStartALearningReview(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	for index := 0; index < reviewEveryTurns-1; index++ {
		sendAndWait(t, test, created.SessionID, "message")
	}
	if _, started := reviewSession(t, test); started {
		t.Fatal("expected no review before the tenth turn")
	}

	sendAndWait(t, test, created.SessionID, "please keep replies short from now on")
	review := waitForReview(t, test)
	prompt := waitForReviewPrompt(t, test, "<miko_review>")
	waitIdle(t, test, review.ID)

	items, _ := test.sessions.Items(context.Background(), review.ID)
	if !strings.Contains(prompt, "<miko_review>") || !strings.Contains(prompt, "User: please keep replies short from now on") {
		t.Fatalf("expected the review prompt with the digest, got:\n%s", prompt)
	}
	for _, item := range items {
		if item.Kind == api.ItemMessage && item.Role == "user" {
			t.Fatal("the review must not show a user message")
		}
	}
	state, _ := test.store.BotReview(context.Background(), created.ID)
	if state.PendingTurns != 0 || state.ReviewedUntil.IsZero() {
		t.Fatalf("expected the counter reset, got %+v", state)
	}
}

func TestOnlyUserTurnsInTheBotsOwnChatCount(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	chat := store.Session{ID: created.SessionID, BotID: created.ID}
	other := store.Session{ID: "run", BotID: created.ID}

	test.bots.OnTurnFinished(context.Background(), session.FinishedTurn{Session: chat, Trigger: session.TriggerUser})
	test.bots.OnTurnFinished(context.Background(), session.FinishedTurn{Session: chat, Trigger: session.TriggerGroup})
	test.bots.OnTurnFinished(context.Background(), session.FinishedTurn{Session: chat, Trigger: "routine Morning"})
	test.bots.OnTurnFinished(context.Background(), session.FinishedTurn{Session: other, Trigger: session.TriggerUser})
	test.bots.OnTurnFinished(context.Background(), session.FinishedTurn{Session: chat, Trigger: session.TriggerUser, Stopped: true})

	state, _ := test.store.BotReview(context.Background(), created.ID)
	if state.PendingTurns != 2 {
		t.Fatalf("expected 2 counted turns, got %d", state.PendingTurns)
	}
}

func TestAnIdleChatWithNewTurnsIsReviewedBeforeCompaction(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	chat, _ := test.store.Session(context.Background(), created.SessionID)

	test.bots.ChatIdle(context.Background(), chat)
	if _, started := reviewSession(t, test); started {
		t.Fatal("expected no review without new turns")
	}
	sendAndWait(t, test, created.SessionID, "my name is Irfan")
	waitForCountedTurn(t, test, created.ID)
	test.bots.ChatIdle(context.Background(), chat)

	waitForReview(t, test)
}

func TestTheDigestKeepsOnlyNewActivity(t *testing.T) {
	cutoff := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	at := func(minutes int) string {
		return cutoff.Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339Nano)
	}
	items := []api.Item{
		{Kind: api.ItemMessage, Role: "user", Text: "old message", CreatedAt: at(-5)},
		{Kind: api.ItemMessage, Role: "user", Text: "check the disk", CreatedAt: at(1)},
		{Kind: api.ItemToolCall, ToolCall: &api.ToolCall{Title: "df -h"}, CreatedAt: at(2)},
		{Kind: api.ItemMessage, Role: "assistant", Text: "42% used", CreatedAt: at(3)},
	}

	digest := reviewDigest(items, cutoff)

	if strings.Contains(digest, "old message") || digest != "User: check the disk\n  (tool) df -h\nYou: 42% used" {
		t.Fatalf("unexpected digest:\n%s", digest)
	}
}

func TestEveryBotTurnRecordsHistoryOnTheComputer(t *testing.T) {
	test := newComputerFixture(t)

	createBot(t, test.fixture)

	deadline := time.Now().Add(3 * time.Second)
	for !test.machine.ranCommand(".miko-history") {
		if time.Now().After(deadline) {
			t.Fatal("expected the history command to run after the turn")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestMarkingATaskDoneStartsALearningReviewOfItsChat(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "done"})

	prompt := waitForReviewPrompt(t, test, "which the user just marked done")
	if !strings.Contains(prompt, `the task "Review PR #42"`) || !strings.Contains(prompt, "Review PR #42 in miko.") {
		t.Fatalf("expected the task's chat in the review, got %q", prompt)
	}
	if strings.Contains(prompt, "list_routines") {
		t.Fatalf("expected a task review to leave routines alone, got %q", prompt)
	}
	waitForReview(t, test)
}

func TestDroppingATaskStartsNoLearningReview(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "dropped"})
	time.Sleep(200 * time.Millisecond)

	if _, found := reviewSession(t, test); found {
		t.Fatal("expected no learning review for a dropped task")
	}
}

func reviewSessionCount(t *testing.T, test fixture) int {
	t.Helper()
	sessions, err := test.sessions.SessionsOf(context.Background(), "")
	if err != nil {
		t.Fatalf("sessions: %v", err)
	}
	count := 0
	for _, candidate := range sessions {
		if candidate.Title == "Learning review" {
			count++
		}
	}
	return count
}

func TestATaskDoneAgainWithNothingNewIsNotReviewedTwice(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)
	callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "done"})
	waitForReview(t, test)

	callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "working"})
	callTool(t, test, created.ID, "update_task", map[string]any{"id": started.TaskID, "status": "done"})
	time.Sleep(200 * time.Millisecond)

	if count := reviewSessionCount(t, test); count != 1 {
		t.Fatalf("expected one review, got %d", count)
	}
}
