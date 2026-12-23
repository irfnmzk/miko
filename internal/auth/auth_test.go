package auth

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

type clock struct{ now time.Time }

func (fake *clock) read() time.Time { return fake.now }

func newService(t *testing.T) (*Service, *clock) {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	fake := &clock{now: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)}
	return NewService(Options{Store: database, Now: fake.read}), fake
}

func pair(t *testing.T, service *Service) string {
	t.Helper()
	ctx := context.Background()
	code, _, err := service.NewPairingCode(ctx)
	if err != nil {
		t.Fatalf("new code: %v", err)
	}
	token, err := service.Pair(ctx, code, "Laptop")
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	return token
}

func TestAPairingCodeSignsInOnce(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	code, _, _ := service.NewPairingCode(ctx)

	token, err := service.Pair(ctx, code, "Laptop")
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	if session, signedIn := service.SessionOf(ctx, token); !signedIn || session.Name != "Laptop" {
		t.Fatalf("expected a signed-in Laptop session, got %+v %v", session, signedIn)
	}
	if _, err := service.Pair(ctx, code, "Phone"); err == nil {
		t.Fatal("expected the code to work only once")
	}
}

func TestAPairingCodeExpiresAfterTenMinutes(t *testing.T) {
	service, fake := newService(t)
	ctx := context.Background()
	code, _, _ := service.NewPairingCode(ctx)
	fake.now = fake.now.Add(PairingLifetime + time.Second)

	if _, err := service.Pair(ctx, code, "Laptop"); err == nil {
		t.Fatal("expected the old code to be refused")
	}
}

func TestTheServerKeepsOnlyHashes(t *testing.T) {
	service, _ := newService(t)
	token := pair(t, service)

	signedIn, _ := service.SessionOf(context.Background(), token)
	sessions, _ := service.Sessions(context.Background(), signedIn.MemberID)

	if len(sessions) != 1 || sessions[0].TokenHash == token || sessions[0].TokenHash != hash(token) {
		t.Fatalf("expected only the token's hash stored, got %+v", sessions)
	}
}

func TestASessionUnusedForNinetyDaysEnds(t *testing.T) {
	service, fake := newService(t)
	token := pair(t, service)
	fake.now = fake.now.Add(IdleLimit - time.Hour)
	if _, signedIn := service.SessionOf(context.Background(), token); !signedIn {
		t.Fatal("expected the session to still work")
	}

	fake.now = fake.now.Add(IdleLimit - time.Hour)
	if _, signedIn := service.SessionOf(context.Background(), token); !signedIn {
		t.Fatal("expected use to keep the session alive")
	}
	fake.now = fake.now.Add(IdleLimit + time.Hour)
	if _, signedIn := service.SessionOf(context.Background(), token); signedIn {
		t.Fatal("expected the idle session to end")
	}
}

func TestRevokingEndsTheSessionAndItsOpenRequests(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	token := pair(t, service)
	session, _ := service.SessionOf(ctx, token)
	request, cancel := context.WithCancel(ctx)
	release := service.Hold(session.ID, cancel)
	defer release()

	if err := service.Revoke(ctx, session.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	if _, signedIn := service.SessionOf(ctx, token); signedIn {
		t.Fatal("expected the revoked token to stop working")
	}
	if request.Err() == nil {
		t.Fatal("expected the open request to end")
	}
}

func TestManyWrongCodesAreSlowedDown(t *testing.T) {
	service, fake := newService(t)
	ctx := context.Background()
	for range maxFailures {
		service.Pair(ctx, "wrong", "")
	}
	code, _, _ := service.NewPairingCode(ctx)

	if _, err := service.Pair(ctx, code, ""); err == nil {
		t.Fatal("expected pairing to pause after many wrong codes")
	}
	fake.now = fake.now.Add(failureWindow + time.Second)
	if _, err := service.Pair(ctx, code, ""); err != nil {
		t.Fatalf("expected pairing to work again after a minute, got %v", err)
	}
}

func TestASessionNameIsTrimmedAndHasADefault(t *testing.T) {
	if got := cleanName("  "); got != defaultName {
		t.Fatalf("expected the default name, got %q", got)
	}
	if got := cleanName(" Phone "); got != "Phone" {
		t.Fatalf("expected a trimmed name, got %q", got)
	}
}

func TestAnAppCodeSignsInOnlyFromTheApp(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	pair(t, service)
	owner, _ := service.options.Store.WorkspaceOwner(ctx)
	browserCode, _, _ := service.NewAppCode(ctx, owner.ID)
	appCode, _, _ := service.NewAppCode(ctx, owner.ID)

	if _, err := service.Pair(ctx, browserCode, "Chrome"); err == nil {
		t.Fatal("a browser signed in with an app code")
	}
	token, err := service.PairFromApp(ctx, appCode, "Pixel")
	if err != nil {
		t.Fatalf("pair from the app: %v", err)
	}
	if session, signedIn := service.SessionOf(ctx, token); !signedIn || session.MemberID != owner.ID {
		t.Fatalf("expected the owner's session, got %+v %v", session, signedIn)
	}
}
