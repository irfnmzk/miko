package account

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/store"
)

var today = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

type fixture struct {
	service   *Service
	store     *store.Store
	usage     map[string]harness.Usage
	forgotten []string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	test := &fixture{store: database, usage: map[string]harness.Usage{}}
	test.service = NewService(Options{
		Store:  database,
		Sealer: secret.ForHome(directory),
		CheckKey: func(ctx context.Context, key string) (string, error) {
			if key == "bad-key" {
				return "", errors.New("Kiro did not accept this key")
			}
			return key + "@example.com", nil
		},
		ReadUsage: func(ctx context.Context, credential harness.Credential) (harness.Usage, error) {
			return test.usage[credential.Key], nil
		},
		Forget: func(ctx context.Context, accountID string) { test.forgotten = append(test.forgotten, accountID) },
		Now:    func() time.Time { return today },
	})
	return test
}

func (test *fixture) add(t *testing.T, label string, used float64) api.AgentAccount {
	t.Helper()
	test.usage[label] = harness.Usage{Plan: "KIRO PRO+", Used: used, Included: 2000, Percent: used / 20, ResetsOn: "2027-01-01"}
	added, err := test.service.Add(context.Background(), api.CreateAgentAccountRequest{Label: label, Key: label})
	if err != nil {
		t.Fatalf("add %s: %v", label, err)
	}
	return added
}

func TestWithoutAccountsTheHostLoginIsUsed(t *testing.T) {
	test := newFixture(t)

	credential, err := test.service.Place(context.Background(), "bot-1")

	if err != nil || credential.AccountID != "" {
		t.Fatalf("expected the host login, got %+v and %v", credential, err)
	}
	if _, usable := test.service.Find(context.Background(), ""); !usable {
		t.Fatal("expected plain sessions to stay usable")
	}
}

func TestANewBotGetsTheAccountWithTheMostCreditsLeft(t *testing.T) {
	test := newFixture(t)
	test.add(t, "kiro-01", 900)
	roomy := test.add(t, "kiro-02", 100)

	credential, err := test.service.Place(context.Background(), "bot-1")

	if err != nil || credential.AccountID != roomy.ID || credential.Key != "kiro-02" {
		t.Fatalf("expected kiro-02 with its key, got %+v and %v", credential, err)
	}
}

func TestABotStaysOnItsAccount(t *testing.T) {
	test := newFixture(t)
	first := test.add(t, "kiro-01", 100)
	ctx := context.Background()
	test.service.Place(ctx, "bot-1")
	test.add(t, "kiro-02", 0)

	credential, _ := test.service.Place(ctx, "bot-1")

	if credential.AccountID != first.ID {
		t.Fatalf("expected bot-1 to stay on kiro-01, got %s", credential.AccountID)
	}
}

func TestBotsSpreadOverAccountsWithEqualCredits(t *testing.T) {
	test := newFixture(t)
	test.add(t, "kiro-01", 0)
	test.add(t, "kiro-02", 0)
	ctx := context.Background()

	first, _ := test.service.Place(ctx, "bot-1")
	second, _ := test.service.Place(ctx, "bot-2")

	if first.AccountID == second.AccountID {
		t.Fatalf("expected two accounts, got %s twice", first.AccountID)
	}
}

func TestAnAccountOutOfCreditsHandsItsBotsToAnother(t *testing.T) {
	test := newFixture(t)
	spent := test.add(t, "kiro-01", 100)
	ctx := context.Background()
	test.service.Place(ctx, "bot-1")
	other := test.add(t, "kiro-02", 500)

	test.service.MarkOutOfCredits(ctx, spent.ID)
	moved, _ := test.service.Place(ctx, "bot-1")

	if moved.AccountID != other.ID {
		t.Fatalf("expected bot-1 on kiro-02, got %s", moved.AccountID)
	}
	if _, usable := test.service.Find(ctx, spent.ID); usable {
		t.Fatal("expected the spent account to be unusable")
	}
	listed, _ := test.service.List(ctx)
	if listed[0].Status != api.AccountOut || listed[0].OutUntil != "2027-01-01" {
		t.Fatalf("expected kiro-01 out until the reset, got %+v", listed[0])
	}
}

func TestReservedAndNearlyFullAccountsTakeNoNewBots(t *testing.T) {
	test := newFixture(t)
	reserved := test.add(t, "kiro-01", 0)
	test.add(t, "kiro-02", 1950)
	ctx := context.Background()
	test.service.SetReserved(ctx, reserved.ID, true)

	_, err := test.service.Place(ctx, "bot-1")

	if _, isProblem := problem.Message(err); !isProblem {
		t.Fatalf("expected a problem saying every account is used up, got %v", err)
	}
}

func TestBotsKeepANearlyFullAccountUntilItRunsOut(t *testing.T) {
	test := newFixture(t)
	nearlyFull := test.add(t, "kiro-01", 1950)
	ctx := context.Background()
	test.service.options.Store.SetAccountOfOwner(ctx, "bot-1", nearlyFull.ID)
	test.add(t, "kiro-02", 0)

	kept, _ := test.service.Place(ctx, "bot-1")
	_, usable := test.service.Find(ctx, nearlyFull.ID)

	if kept.AccountID != nearlyFull.ID || !usable {
		t.Fatalf("expected bot-1 to stay on the nearly full account, got %s and usable %v", kept.AccountID, usable)
	}
}

func TestAddingAKeyKiroRejectsFails(t *testing.T) {
	test := newFixture(t)

	_, err := test.service.Add(context.Background(), api.CreateAgentAccountRequest{Label: "kiro-01", Key: "bad-key"})

	if message, _ := problem.Message(err); message != "Kiro did not accept this key" {
		t.Fatalf("expected the key to be refused, got %v", err)
	}
}

func TestTheSameKeyCannotBeAddedTwice(t *testing.T) {
	test := newFixture(t)
	test.add(t, "kiro-01", 0)

	_, err := test.service.Add(context.Background(), api.CreateAgentAccountRequest{Label: "other", Key: "kiro-01"})

	if _, isProblem := problem.Message(err); !isProblem {
		t.Fatalf("expected a duplicate problem, got %v", err)
	}
}

func TestAKeyWithoutAnEmailCannotBeAddedTwiceUnderAnotherName(t *testing.T) {
	test := newFixture(t)
	test.service.options.CheckKey = func(ctx context.Context, key string) (string, error) { return "", nil }
	test.add(t, "kiro-01", 0)

	_, err := test.service.Add(context.Background(), api.CreateAgentAccountRequest{Label: "kiro-02", Key: "kiro-01"})

	if message, _ := problem.Message(err); message != "This key is already added as kiro-01." {
		t.Fatalf("expected the same key to be refused, got %v", err)
	}
}

func TestAddedAccountsShowTheirUsage(t *testing.T) {
	test := newFixture(t)

	added := test.add(t, "kiro-01", 120)

	if added.Email != "kiro-01@example.com" || added.Used != 120 || added.Included != 2000 || added.Status != api.AccountReady {
		t.Fatalf("unexpected account %+v", added)
	}
}

func TestRemovingAnAccountStopsItsKiro(t *testing.T) {
	test := newFixture(t)
	added := test.add(t, "kiro-01", 0)

	if err := test.service.Remove(context.Background(), added.ID); err != nil {
		t.Fatalf("remove: %v", err)
	}

	if len(test.forgotten) != 1 || test.forgotten[0] != added.ID {
		t.Fatalf("expected the pool to forget %s, got %v", added.ID, test.forgotten)
	}
}

func TestAccountsSignTheAgentIn(t *testing.T) {
	test := newFixture(t)
	test.add(t, "kiro-01", 0)
	test.add(t, "kiro-02", 0)
	signedOut := func(ctx context.Context) harness.Readiness { return harness.Readiness{Installed: true} }

	readiness := test.service.Readiness(signedOut)(context.Background())

	if !readiness.SignedIn || readiness.Account != "2 accounts" {
		t.Fatalf("expected signed in with 2 accounts, got %+v", readiness)
	}
}
