package session

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

type cardWaitPublishGate struct {
	mutex       sync.Mutex
	entered     chan struct{}
	release     chan struct{}
	used        bool
	releaseOnce sync.Once
}

func (gate *cardWaitPublishGate) Publish(event api.Event) {
	if event.Type != api.EventSessionChanged {
		return
	}
	gate.mutex.Lock()
	if gate.used {
		gate.mutex.Unlock()
		return
	}
	gate.used = true
	close(gate.entered)
	gate.mutex.Unlock()
	<-gate.release
}

func (gate *cardWaitPublishGate) open() {
	gate.releaseOnce.Do(func() { close(gate.release) })
}

func TestAWorkingComputerCardKeepsTheHeldTurnForTheNextMessage(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	ctx, hold := WithCardHold(context.Background())
	card, err := test.service.AddComputerCard(ctx, ComputerCardRequest{ChatSessionID: bot.ID, BotSessionID: bot.ID, Text: "Create new computer builds?", Card: api.ComputerCard{BotID: bot.BotID, Action: api.ComputerCardCreate, Computer: "builds"}})
	if err != nil {
		t.Fatalf("add computer card: %v", err)
	}
	gate := &cardWaitPublishGate{entered: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(gate.open)
	test.service.options.Publisher = gate
	results := make(chan heldResult, 1)
	go func() {
		answer, answered := test.service.AwaitCard(ctx, hold, false)
		results <- heldResult{answer: answer, answered: answered}
	}()

	<-gate.entered
	if _, err := test.service.UpdateComputerCard(context.Background(), card.ID, api.ComputerCardWorking, "Pulling computer image…", ""); err != nil {
		t.Fatalf("mark computer card working: %v", err)
	}
	gate.open()
	message, err := test.service.SendMessage(context.Background(), bot.ID, api.SendMessageRequest{Text: "how long will it take?"})
	if err != nil {
		t.Fatalf("send message while the computer request runs: %v", err)
	}
	if message.Text != "how long will it take?" {
		t.Fatalf("expected the queued message, got %+v", message)
	}
	if !test.service.isWaitedOn(card.ID) || !test.service.IsWaitingOnCard(bot.ID) {
		t.Fatal("expected the working computer card to keep its waiter")
	}
	if _, err := test.service.SettleComputerCard(context.Background(), card.ID, api.ComputerCardDone, "", "The user approved: Create new computer builds?\nDone."); err != nil {
		t.Fatalf("settle computer card: %v", err)
	}
	result := <-results
	if !result.answered || !strings.Contains(result.answer.Note, "Done.") {
		t.Fatalf("expected the completion note in the held turn, got %+v", result)
	}
	if test.service.isWaitedOn(card.ID) || test.service.IsWaitingOnCard(bot.ID) {
		t.Fatal("expected settlement to clear the waiter and waiting state")
	}
	close(fake.release)
	waitUntil(t, func() bool { return promptCount(fake) == 2 })
	items := turnFinishes(t, test, bot.ID)

	if !hasUserMessage(items, "how long will it take?") {
		t.Fatalf("expected the follow-up message in the chat, got %+v", items)
	}
	if !strings.Contains(lastPrompt(fake), "how long will it take?") {
		t.Fatalf("expected the follow-up message in the next turn, got %q", lastPrompt(fake))
	}
}

func TestCancellingAWorkingComputerCardCleansUpTheWaiter(t *testing.T) {
	test, fake, bot := busyBotChat(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx, hold := WithCardHold(ctx)
	card, err := test.service.AddComputerCard(ctx, ComputerCardRequest{ChatSessionID: bot.ID, BotSessionID: bot.ID, Text: "Create new computer builds?", Card: api.ComputerCard{BotID: bot.BotID, Action: api.ComputerCardCreate, Computer: "builds"}})
	if err != nil {
		t.Fatalf("add computer card: %v", err)
	}
	gate := &cardWaitPublishGate{entered: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(gate.open)
	test.service.options.Publisher = gate
	results := make(chan heldResult, 1)
	go func() {
		answer, answered := test.service.AwaitCard(ctx, hold, false)
		results <- heldResult{answer: answer, answered: answered}
	}()

	<-gate.entered
	if _, err := test.service.UpdateComputerCard(context.Background(), card.ID, api.ComputerCardWorking, "Pulling computer image…", ""); err != nil {
		t.Fatalf("mark computer card working: %v", err)
	}
	cancel()
	gate.open()
	result := <-results
	if result.answered {
		t.Fatalf("expected cancellation to end the hold without an answer, got %+v", result)
	}
	if test.service.isWaitedOn(card.ID) || test.service.IsWaitingOnCard(bot.ID) {
		t.Fatal("expected cancellation to clear the waiter and waiting state")
	}
	if _, err := test.service.SettleComputerCard(context.Background(), card.ID, api.ComputerCardDone, "", "The user approved: Create new computer builds?\nDone."); err != nil {
		t.Fatalf("settle computer card: %v", err)
	}
	close(fake.release)
	waitUntil(t, func() bool { return promptCount(fake) == 2 })
	turnFinishes(t, test, bot.ID)

	if !strings.Contains(lastPrompt(fake), "Done.") {
		t.Fatalf("expected the completion to start the next turn, got %q", lastPrompt(fake))
	}
}
