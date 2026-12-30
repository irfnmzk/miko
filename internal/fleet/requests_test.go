package fleet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type requestPublisher struct{}

func (requestPublisher) Publish(api.Event) {}

func newRequestFixture(t *testing.T) fixture {
	t.Helper()
	runtime, _ := loggingRuntime(t)
	test := newFixture(t, runtime)
	test.sizeLocal(t, 32, 65536)
	test.service.SetSessions(session.NewService(session.Options{
		Store:     test.store,
		Publisher: requestPublisher{},
		Harnesses: []harness.Harness{idleHarness{}},
	}))
	return test
}

func (test fixture) addRequestBot(t *testing.T, id string, ownerID string) store.Bot {
	t.Helper()
	now := time.Now()
	sessionID := "chat-" + id
	if err := test.store.CreateSession(context.Background(), store.Session{ID: sessionID, Location: "bot", Cwd: "/tmp", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot session: %v", err)
	}
	bot := store.Bot{ID: id, OwnerID: ownerID, Name: id, SessionID: sessionID, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateBot(context.Background(), bot); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	return bot
}

func machineBackedRequest(bot store.Bot, name string) ComputerRequestInput {
	return ComputerRequestInput{
		BotID:         bot.ID,
		BotSessionID:  bot.SessionID,
		ChatSessionID: bot.SessionID,
		Action:        string(api.ComputerCardCreate),
		Name:          name,
		Machine:       "This machine",
		CPUs:          1,
		MemoryGB:      1,
	}
}

func noComputer(t *testing.T, test fixture, name string) {
	t.Helper()
	if _, err := test.store.ComputerByName(context.Background(), name); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected no %s computer, got %v", name, err)
	}
}

func openRequest(t *testing.T, test fixture, botID string) store.ComputerRequest {
	t.Helper()
	requests, err := test.store.OpenComputerRequests(context.Background(), botID)
	if err != nil || len(requests) != 1 {
		t.Fatalf("open requests = %+v, %v", requests, err)
	}
	return requests[0]
}

func TestOnlyOwnersCanRequestMachineBackedComputers(t *testing.T) {
	test := newRequestFixture(t)
	memberContext := test.addMember(t, "member", store.RoleMember)
	memberBot := test.addRequestBot(t, "member-bot", "member")

	_, err := test.service.Request(memberContext, machineBackedRequest(memberBot, "member-builds"))
	if err != member.ErrOwnerOnly {
		t.Fatalf("member request error = %v", err)
	}
	requests, requestErr := test.store.OpenComputerRequests(context.Background(), memberBot.ID)
	if requestErr != nil || len(requests) != 0 {
		t.Fatalf("member requests = %+v, %v", requests, requestErr)
	}
	noComputer(t, test, "member-builds")

	ownerContext := test.addMember(t, "owner", store.RoleOwner)
	ownerBot := test.addRequestBot(t, "owner-bot", "owner")
	summary, err := test.service.Request(ownerContext, machineBackedRequest(ownerBot, "owner-builds"))
	if err != nil || summary == "" {
		t.Fatalf("owner request = %q, %v", summary, err)
	}
	if request := openRequest(t, test, ownerBot.ID); request.State != store.ComputerRequestPending {
		t.Fatalf("owner request state = %q", request.State)
	}
}

func TestComputerCreationApprovalRejectsLegacyMemberRequests(t *testing.T) {
	test := newRequestFixture(t)
	memberContext := test.addMember(t, "member", store.RoleMember)
	bot := test.addRequestBot(t, "member-bot", "member")
	request := legacyCreationRequest(t, test, bot, "legacy-builds")

	err := test.service.Approve(memberContext, request.ID)
	if err != member.ErrOwnerOnly {
		t.Fatalf("member approval error = %v", err)
	}
	stored, err := test.store.ComputerRequest(context.Background(), request.ID)
	if err != nil || stored.State != store.ComputerRequestPending {
		t.Fatalf("request after rejected approval = %+v, %v", stored, err)
	}
	noComputer(t, test, "legacy-builds")
}

func TestComputerCreationExecutionRechecksLostOwnerAccess(t *testing.T) {
	test := newRequestFixture(t)
	ownerContext := test.addMember(t, "owner", store.RoleOwner)
	bot := test.addRequestBot(t, "owner-bot", "owner")
	if _, err := test.service.Request(ownerContext, machineBackedRequest(bot, "lost-owner-builds")); err != nil {
		t.Fatalf("request computer: %v", err)
	}
	request := openRequest(t, test, bot.ID)
	if err := test.store.MarkMemberRemoved(context.Background(), "owner", time.Now()); err != nil {
		t.Fatalf("remove owner: %v", err)
	}

	_, err := test.service.perform(context.Background(), request, func(string) {})
	if err != member.ErrOwnerOnly {
		t.Fatalf("execution after lost access error = %v", err)
	}
	noComputer(t, test, "lost-owner-builds")
}

func TestAnOwnerCanExecuteAMachineBackedComputerRequest(t *testing.T) {
	test := newRequestFixture(t)
	ownerContext := test.addMember(t, "owner", store.RoleOwner)
	bot := test.addRequestBot(t, "owner-bot", "owner")
	if _, err := test.service.Request(ownerContext, machineBackedRequest(bot, "owner-builds")); err != nil {
		t.Fatalf("request computer: %v", err)
	}
	request := openRequest(t, test, bot.ID)

	result, err := test.service.perform(context.Background(), request, func(string) {})
	created, readErr := test.store.ComputerByName(context.Background(), "owner-builds")
	if err != nil || readErr != nil || created.OwnerID != "owner" || result == "" {
		t.Fatalf("owner execution = %q, %v, %+v, %v", result, err, created, readErr)
	}
}

func legacyCreationRequest(t *testing.T, test fixture, bot store.Bot, name string) store.ComputerRequest {
	t.Helper()
	requestID := "request-" + bot.ID
	card, err := test.service.sessions.AddComputerCard(context.Background(), session.ComputerCardRequest{
		ChatSessionID: bot.SessionID,
		BotSessionID:  bot.SessionID,
		Text:          CardText(string(api.ComputerCardCreate), name),
		Card: api.ComputerCard{
			RequestID: requestID,
			BotID:     bot.ID,
			Action:    api.ComputerCardCreate,
			Computer:  name,
		},
	})
	if err != nil {
		t.Fatalf("add computer card: %v", err)
	}
	now := time.Now()
	request := store.ComputerRequest{
		ID:        requestID,
		BotID:     bot.ID,
		ItemID:    card.ID,
		Action:    string(api.ComputerCardCreate),
		Name:      name,
		MachineID: store.LocalMachineID,
		CPUs:      1,
		MemoryMB:  1024,
		State:     store.ComputerRequestPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := test.store.CreateComputerRequest(context.Background(), request); err != nil {
		t.Fatalf("create legacy request: %v", err)
	}
	return request
}
