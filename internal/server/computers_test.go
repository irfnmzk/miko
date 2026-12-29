package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/auth"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

type computerServerFixture struct {
	auth    *auth.Service
	handler http.Handler
	store   *store.Store
}

func newComputerServerFixture(t *testing.T) computerServerFixture {
	t.Helper()
	home := t.TempDir()
	database, err := store.Open(filepath.Join(home, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	moment := time.Date(2026, 12, 29, 16, 0, 0, 0, time.UTC)
	ctx := context.Background()
	if err := database.EnsureLocalMachine(ctx, "true", moment); err != nil {
		t.Fatalf("add local machine: %v", err)
	}
	if err := database.SaveMachineCapacity(ctx, store.LocalMachineID, 8, 16384); err != nil {
		t.Fatalf("size local machine: %v", err)
	}
	authentication := auth.NewService(auth.Options{Store: database, Now: func() time.Time { return moment }})
	computers := fleet.New(fleet.Options{
		Store:        database,
		Home:         home,
		HostRoot:     filepath.Join(home, "bots"),
		LocalCommand: "true",
		BuiltInName:  "miko-computer-test",
		Image:        "miko-computer:test",
		Now:          func() time.Time { return moment },
	})
	t.Cleanup(computers.Close)
	hub := NewHub()
	handler := New(Dependencies{
		ListenAddress: "127.0.0.1:7420",
		Auth:          authentication,
		Members:       member.NewService(member.Options{Store: database}),
		Fleet:         computers,
		Store:         database,
		Hub:           hub,
	})
	return computerServerFixture{auth: authentication, handler: handler, store: database}
}

func (fixture computerServerFixture) pairOwner(t *testing.T) string {
	t.Helper()
	code, _, err := fixture.auth.NewPairingCode(context.Background())
	if err != nil {
		t.Fatalf("new owner pairing code: %v", err)
	}
	token, err := fixture.auth.Pair(context.Background(), code, "Owner device")
	if err != nil {
		t.Fatalf("pair owner: %v", err)
	}
	return token
}

func (fixture computerServerFixture) pairMember(t *testing.T) string {
	t.Helper()
	code, _, err := fixture.auth.NewInvite(context.Background())
	if err != nil {
		t.Fatalf("new member invite: %v", err)
	}
	token, err := fixture.auth.Pair(context.Background(), code, "Member device")
	if err != nil {
		t.Fatalf("pair member: %v", err)
	}
	return token
}

func createComputerRequest(token string, name string) *http.Request {
	request := httptest.NewRequest(
		http.MethodPost,
		"http://127.0.0.1:7420/api/computers",
		strings.NewReader(`{"name":"`+name+`","machineId":"local","cpus":2,"memoryMb":2048}`),
	)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	return request
}

func TestOnlyTheOwnerCanCreateAMachineBackedComputer(t *testing.T) {
	fixture := newComputerServerFixture(t)
	ownerToken := fixture.pairOwner(t)
	memberToken := fixture.pairMember(t)

	denied := serve(fixture.handler, createComputerRequest(memberToken, "member-builds"))
	if denied.Code != http.StatusBadRequest || !strings.Contains(denied.Body.String(), member.ErrOwnerOnly.Error()) {
		t.Fatalf("member creation response = %d %q", denied.Code, denied.Body.String())
	}
	if _, err := fixture.store.ComputerByName(context.Background(), "member-builds"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("member creation persisted a computer: %v", err)
	}

	allowed := serve(fixture.handler, createComputerRequest(ownerToken, "owner-builds"))
	if allowed.Code != http.StatusCreated {
		t.Fatalf("owner creation response = %d %q", allowed.Code, allowed.Body.String())
	}
	ownerSession, signedIn := fixture.auth.SessionOf(context.Background(), ownerToken)
	created, err := fixture.store.ComputerByName(context.Background(), "owner-builds")
	if !signedIn || err != nil || created.OwnerID != ownerSession.MemberID {
		t.Fatalf("owner creation persisted %+v for session %+v: %v", created, ownerSession, err)
	}
}
