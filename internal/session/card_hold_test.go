package session

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type heldResult struct {
	answer   CardAnswer
	answered bool
}

func busyBotChat(t *testing.T) (fixture, *fakeHarness, store.Session) {
	t.Helper()
	fake := &fakeHarness{reply: []string{"ok"}, release: make(chan struct{})}
	test := newFixture(t, fake)
	bot := botChat(t, test)
	if _, err := test.service.SendMessage(context.Background(), bot.ID, api.SendMessageRequest{Text: "push the release"}); err != nil {
		t.Fatalf("send message: %v", err)
	}
	waitUntil(t, func() bool { return promptCount(fake) == 1 })
	return test, fake, bot
}

func holdApproval(t *testing.T, ctx context.Context, test fixture, bot store.Session, request CardRequest, runsCall bool) (store.Item, chan heldResult) {
	t.Helper()
	ctx, hold := WithCardHold(ctx)
	request.ChatSessionID = bot.ID
	request.BotSessionID = bot.ID
	request.BotID = bot.BotID
	card, err := test.service.RequestApproval(ctx, request)
	if err != nil {
		t.Fatalf("request approval: %v", err)
	}
	results := make(chan heldResult, 1)
	go func() {
		answer, answered := test.service.AwaitCard(ctx, hold, runsCall)
		results <- heldResult{answer: answer, answered: answered}
	}()
	waitUntil(t, func() bool { return test.service.isWaitedOn(card.ID) })
	return card, results
}

func TestAnAnswerReachesTheToolCallWaitingOnItsCardWithoutANewTurn(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Push the v1 tag"}, false)

	if _, err := test.service.AnswerCard(context.Background(), bot.ID, card.ID, "allow"); err != nil {
		t.Fatalf("answer card: %v", err)
	}
	result := <-results
	close(fake.release)
	turnFinishes(t, test, bot.ID)

	if !result.answered || !strings.Contains(result.answer.Note, "The user allowed: Push the v1 tag") {
		t.Fatalf("expected the tool call to get the answer, got %+v", result)
	}
	if count := promptCount(fake); count != 1 {
		t.Fatalf("expected the answer to stay in the same turn, got %d prompts", count)
	}
}

func TestAChatWaitingOnACardIsNotShownAsWorking(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Push the v1 tag"}, false)

	working := test.service.IsWorking(bot.ID)
	waiting := test.service.IsWaitingOnCard(bot.ID)
	turnsAtWork := test.service.RunningTurns()
	test.service.AnswerCard(context.Background(), bot.ID, card.ID, "deny")
	<-results
	close(fake.release)
	turnFinishes(t, test, bot.ID)

	if working || !waiting || turnsAtWork != 0 {
		t.Fatalf("expected the chat to wait on the user, got working %v waiting %v turns %d", working, waiting, turnsAtWork)
	}
}

func TestWritingWhileTheBotWaitsOnACardAnswersItThroughTheToolCall(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Push the v1 tag"}, false)

	if _, err := test.service.SendMessage(context.Background(), bot.ID, api.SendMessageRequest{Text: "tag v2 instead"}); err != nil {
		t.Fatalf("send message: %v", err)
	}
	result := <-results
	close(fake.release)
	items := turnFinishes(t, test, bot.ID)

	if !result.answered || !strings.Contains(result.answer.Note, "tag v2 instead") || result.answer.Allowed {
		t.Fatalf("expected the message as the tool's answer, got %+v", result)
	}
	stored, _ := test.store.Item(context.Background(), card.ID)
	if decodeCard(stored.Payload).State != api.CardSkipped {
		t.Fatalf("expected the card skipped, got %q", decodeCard(stored.Payload).State)
	}
	if count := promptCount(fake); count != 1 {
		t.Fatalf("expected no new turn for the message, got %d prompts", count)
	}
	if !hasUserMessage(items, "tag v2 instead") {
		t.Fatalf("expected the message in the chat, got %+v", items)
	}
}

func TestAnAnswerAfterTheWaitEndedWakesTheBotWithANewTurn(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	ctx, stopWaiting := context.WithCancel(context.Background())
	card, results := holdApproval(t, ctx, test, bot, CardRequest{Text: "Push the v1 tag"}, false)

	stopWaiting()
	result := <-results
	close(fake.release)
	turnFinishes(t, test, bot.ID)
	test.service.AnswerCard(context.Background(), bot.ID, card.ID, "allow")
	waitUntil(t, func() bool { return promptCount(fake) == 2 })
	turnFinishes(t, test, bot.ID)

	if result.answered {
		t.Fatalf("expected the wait to end without an answer, got %+v", result)
	}
	if !strings.Contains(lastPrompt(fake), "The user allowed: Push the v1 tag") {
		t.Fatalf("expected a new turn with the answer, got %q", lastPrompt(fake))
	}
}

func TestATurnThatEndsStopsItsWaitAndTheAnswerStartsANewTurn(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Push the v1 tag"}, false)

	test.service.Cancel(context.Background(), bot.ID)
	result := <-results
	turnFinishes(t, test, bot.ID)
	test.service.AnswerCard(context.Background(), bot.ID, card.ID, "deny")
	waitUntil(t, func() bool { return promptCount(fake) == 2 })
	turnFinishes(t, test, bot.ID)

	if result.answered || !strings.Contains(lastPrompt(fake), "The user denied: Push the v1 tag") {
		t.Fatalf("expected the denial in a new turn, got %+v and %q", result, lastPrompt(fake))
	}
}

func TestAWaiterThatRunsTheHeldCallItselfIsAllowedInsteadOfMikoRunningIt(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	var ran atomic.Int32
	test.service.SetToolCallRunner(func(ctx context.Context, botID string, call HeldToolCall) string {
		ran.Add(1)
		return "pushed"
	})
	call := &HeldToolCall{Tool: "pc_command", Arguments: json.RawMessage(`{"line":"git push"}`)}
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Run on your PC: git push", ToolCall: call}, true)

	test.service.AnswerCard(context.Background(), bot.ID, card.ID, "allow")
	result := <-results
	close(fake.release)
	turnFinishes(t, test, bot.ID)

	if !result.answered || !result.answer.Allowed || ran.Load() != 0 {
		t.Fatalf("expected the waiter to be allowed to run it, got %+v and %d runs", result, ran.Load())
	}
}

func TestMikoRunsAHeldCallAndHandsItsResultToTheWaitingToolCall(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	test.service.SetToolCallRunner(func(ctx context.Context, botID string, call HeldToolCall) string {
		return "sent to ana"
	})
	call := &HeldToolCall{Tool: "gmail_send", Arguments: json.RawMessage(`{"to":"ana"}`)}
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Can I use Gmail?", ToolCall: call}, false)

	test.service.AnswerCard(context.Background(), bot.ID, card.ID, "allow")
	result := <-results
	close(fake.release)
	turnFinishes(t, test, bot.ID)

	if !result.answered || !strings.Contains(result.answer.Note, "sent to ana") {
		t.Fatalf("expected the call's result as the answer, got %+v", result)
	}
	if count := promptCount(fake); count != 1 {
		t.Fatalf("expected no new turn, got %d prompts", count)
	}
}

func TestTheBotMayAskForAnotherApprovalAfterTheFirstWasAnswered(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	card, results := holdApproval(t, context.Background(), test, bot, CardRequest{Text: "Push the v1 tag"}, false)
	test.service.AnswerCard(context.Background(), bot.ID, card.ID, "allow")
	<-results

	second, err := test.service.RequestApproval(context.Background(), CardRequest{ChatSessionID: bot.ID, BotSessionID: bot.ID, Text: "Publish the release"})
	close(fake.release)
	turnFinishes(t, test, bot.ID)

	if err != nil || second.ID == "" {
		t.Fatalf("expected a second approval after the first was answered, got %v", err)
	}
}

func hasUserMessage(items []api.Item, text string) bool {
	for _, item := range items {
		if item.Kind == api.ItemMessage && item.Role == "user" && item.Text == text {
			return true
		}
	}
	return false
}

func TestAMessageWhileAnApprovedComputerRequestRunsWaitsForTheNextTurn(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	ctx, hold := WithCardHold(context.Background())
	card, err := test.service.AddComputerCard(ctx, ComputerCardRequest{ChatSessionID: bot.ID, BotSessionID: bot.ID, Text: "Create new computer builds?", Card: api.ComputerCard{BotID: bot.BotID, Action: api.ComputerCardCreate, Computer: "builds"}})
	if err != nil {
		t.Fatalf("add computer card: %v", err)
	}
	results := make(chan heldResult, 1)
	go func() {
		answer, answered := test.service.AwaitCard(ctx, hold, false)
		results <- heldResult{answer: answer, answered: answered}
	}()
	waitUntil(t, func() bool { return test.service.isWaitedOn(card.ID) })
	test.service.UpdateComputerCard(context.Background(), card.ID, api.ComputerCardWorking, "Pulling computer image…", "")

	_, sendErr := test.service.SendMessage(context.Background(), bot.ID, api.SendMessageRequest{Text: "how long will it take?"})
	test.service.SettleComputerCard(context.Background(), card.ID, api.ComputerCardDone, "", "The user approved: Create new computer builds?\nDone.")
	result := <-results
	close(fake.release)
	waitUntil(t, func() bool { return promptCount(fake) == 2 })
	turnFinishes(t, test, bot.ID)

	if sendErr != nil {
		t.Fatalf("expected the message accepted while the request runs, got %v", sendErr)
	}
	if !result.answered || !strings.Contains(result.answer.Note, "Done.") {
		t.Fatalf("expected the finished request as the answer, got %+v", result)
	}
	if !strings.Contains(lastPrompt(fake), "how long will it take?") {
		t.Fatalf("expected the message as the next turn, got %q", lastPrompt(fake))
	}
}
