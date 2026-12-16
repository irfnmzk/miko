package connection

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/connection/fakemcp"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

func signedIn(t *testing.T, test fixture, memberID string) context.Context {
	t.Helper()
	now := time.Now()
	person := store.Member{ID: memberID, Name: memberID, Role: store.RoleMember, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateMember(context.Background(), person); err != nil {
		t.Fatalf("create member: %v", err)
	}
	return member.WithCurrent(context.Background(), person)
}

func addBotOf(t *testing.T, test fixture, ownerID string, id string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	chat := store.Session{ID: "chat-" + id, Title: id, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateSession(ctx, chat); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	if err := test.store.CreateBot(ctx, store.Bot{ID: id, OwnerID: ownerID, Name: id, SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
}

func TestAGuestTurnAsksTheOwnerEvenForAnAllowedTool(t *testing.T) {
	test := newFixture(t, true)
	server := fakemcp.New(t, fakemcp.Open)
	addBot(t, test, "ada")
	connection := connectOpenServer(t, test, server)
	test.service.Grant(context.Background(), connection.ID, "ada")

	outcome, err := test.service.UseTool(context.Background(), "ada", "fake__echo", json.RawMessage(`{"text":"hi"}`), true)

	if err != nil || !outcome.NeedsApproval {
		t.Fatalf("expected an approval card, got %+v, %v", outcome, err)
	}
	if calls := server.Calls(); len(calls) != 0 {
		t.Fatalf("expected no call before approval, got %v", calls)
	}
}

func TestAMembersConnectionIsHiddenFromOtherMembers(t *testing.T) {
	test := newFixture(t, true)
	server := fakemcp.New(t, fakemcp.Open)
	irfan := signedIn(t, test, "irfan")
	rina := signedIn(t, test, "rina")
	response, err := test.service.Add(irfan, api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	listed, _ := test.service.List(rina)
	_, detailsErr := test.service.Details(rina, response.Connection.ID)
	removeErr := test.service.Remove(rina, response.Connection.ID)

	if len(listed) != 0 || detailsErr == nil || removeErr == nil {
		t.Fatalf("expected Rina to see nothing, got %+v, %v, %v", listed, detailsErr, removeErr)
	}
}

func TestAConnectionCannotBeGivenToSomeoneElsesBot(t *testing.T) {
	test := newFixture(t, true)
	server := fakemcp.New(t, fakemcp.Open)
	irfan := signedIn(t, test, "irfan")
	signedIn(t, test, "rina")
	addBotOf(t, test, "rina", "scout")
	response, _ := test.service.Add(irfan, api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})

	if err := test.service.Grant(irfan, response.Connection.ID, "scout"); err == nil {
		t.Fatal("expected the grant to be refused")
	}
}

func TestTwoMembersCanConnectTheSameServer(t *testing.T) {
	test := newFixture(t, true)
	server := fakemcp.New(t, fakemcp.Open)
	irfan := signedIn(t, test, "irfan")
	rina := signedIn(t, test, "rina")

	_, first := test.service.Add(irfan, api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})
	_, second := test.service.Add(rina, api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})

	if first != nil || second != nil {
		t.Fatalf("expected both to connect, got %v and %v", first, second)
	}
}
