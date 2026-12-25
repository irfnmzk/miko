package kiro

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

type fakeAccounts struct {
	mutex     sync.Mutex
	placed    harness.Credential
	usable    map[string]harness.Credential
	exhausted []string
}

func (fake *fakeAccounts) accounts() Accounts {
	return Accounts{
		Place: func(ctx context.Context, owner string) (harness.Credential, error) {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			return fake.placed, nil
		},
		Find: func(ctx context.Context, accountID string) (harness.Credential, bool) {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			if accountID == "" {
				return harness.Credential{}, len(fake.usable) == 0
			}
			credential, found := fake.usable[accountID]
			return credential, found
		},
		Keep: func(ctx context.Context, accountID string) (harness.Credential, bool) {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			credential, found := fake.usable[accountID]
			return credential, found || accountID == ""
		},
		Exhausted: func(ctx context.Context, accountID string) {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			fake.exhausted = append(fake.exhausted, accountID)
			delete(fake.usable, accountID)
		},
	}
}

func startFakePool(t *testing.T, accounts *fakeAccounts) (*Pool, *collectedEvents, *lockedBuffer, string) {
	t.Helper()
	t.Setenv(fakeAgentVariable, "1")
	events := &collectedEvents{}
	logs := &lockedBuffer{}
	dataRoot := t.TempDir()
	pool := NewPool(PoolOptions{
		Agent:    Options{Command: os.Args[0], Arguments: []string{}, Logs: logs, Listener: events.listen},
		DataRoot: dataRoot,
		Accounts: accounts.accounts(),
	})
	t.Cleanup(func() { pool.Close(context.Background()) })
	return pool, events, logs, dataRoot
}

func TestASessionOnAnAccountCarriesTheAccountInItsID(t *testing.T) {
	credential := harness.Credential{AccountID: "team-01", Key: "key-01"}
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{"team-01": credential}}
	pool, events, _, _ := startFakePool(t, accounts)
	ctx := context.Background()

	sessionID, err := pool.NewSession(ctx, harness.Setup{Cwd: t.TempDir(), Owner: "bot-1"})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	if _, err := pool.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"}); err != nil {
		t.Fatalf("prompt: %v", err)
	}

	if sessionID != "team-01/fake-session" {
		t.Fatalf("expected the account in the session id, got %q", sessionID)
	}
	streamed := events.ofKind(harness.EventTextDelta)
	if len(streamed) == 0 || streamed[0].HarnessSessionID != sessionID {
		t.Fatalf("expected events for %q, got %+v", sessionID, streamed)
	}
}

func TestEachAccountRunsKiroWithItsOwnKeyAndDataFolder(t *testing.T) {
	credential := harness.Credential{AccountID: "team-01", Key: "key-01"}
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{"team-01": credential}}
	pool, _, logs, dataRoot := startFakePool(t, accounts)

	pool.NewSession(context.Background(), harness.Setup{Cwd: t.TempDir()})

	waitForLog(t, logs, "account key=key-01 data="+filepath.Join(dataRoot, "team-01"))
}

func TestWithoutAccountsTheHostLoginKeepsPlainSessionIDs(t *testing.T) {
	pool, _, logs, _ := startFakePool(t, &fakeAccounts{})

	sessionID, err := pool.NewSession(context.Background(), harness.Setup{Cwd: t.TempDir()})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}

	if sessionID != "fake-session" {
		t.Fatalf("expected a plain session id, got %q", sessionID)
	}
	waitForLog(t, logs, "account key= data=")
}

func TestAnAccountOutOfCreditsIsReportedAndCanNoLongerResume(t *testing.T) {
	credential := harness.Credential{AccountID: "team-02", Key: spentKey}
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{"team-02": credential}}
	pool, _, _, _ := startFakePool(t, accounts)
	ctx := context.Background()
	sessionID, _ := pool.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	_, err := pool.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"})

	if !errors.Is(err, harness.ErrOutOfCredits) {
		t.Fatalf("expected ErrOutOfCredits, got %v", err)
	}
	if len(accounts.exhausted) != 1 || accounts.exhausted[0] != "team-02" {
		t.Fatalf("expected team-02 to be marked out of credits, got %v", accounts.exhausted)
	}
	if err := pool.ResumeSession(ctx, sessionID, harness.Setup{Cwd: t.TempDir()}); !errors.Is(err, errAccountUnavailable) {
		t.Fatalf("expected the session to be refused, got %v", err)
	}
}

func TestOldPlainSessionsAreRefusedOnceAccountsExist(t *testing.T) {
	credential := harness.Credential{AccountID: "team-01", Key: "key-01"}
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{"team-01": credential}}
	pool, _, _, _ := startFakePool(t, accounts)

	err := pool.ResumeSession(context.Background(), "sess_from_the_host_login", harness.Setup{Cwd: t.TempDir()})

	if !errors.Is(err, errAccountUnavailable) {
		t.Fatalf("expected the host session to be refused, got %v", err)
	}
}

func TestForgettingAnAccountDeletesItsDataFolder(t *testing.T) {
	credential := harness.Credential{AccountID: "team-01", Key: "key-01"}
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{"team-01": credential}}
	pool, _, _, dataRoot := startFakePool(t, accounts)
	pool.NewSession(context.Background(), harness.Setup{Cwd: t.TempDir()})

	pool.Forget(context.Background(), "team-01")

	if _, err := os.Stat(filepath.Join(dataRoot, "team-01")); !os.IsNotExist(err) {
		t.Fatalf("expected the data folder to be gone, got %v", err)
	}
}

func TestOnlyTheMonthlyLimitCountsAsOutOfCredits(t *testing.T) {
	cases := map[string]bool{
		"acp error -32603: The monthly usage limit has been reached": true,
		"service error MONTHLY_REQUEST_COUNT":                        true,
		"Too many requests have been sent recently":                  false,
	}
	for message, expected := range cases {
		if isMonthlyLimit(errors.New(message)) != expected {
			t.Fatalf("expected %v for %q", expected, message)
		}
	}
	if !strings.Contains(promptError(errors.New("The monthly usage limit has been reached")).Error(), "monthly usage limit") {
		t.Fatal("expected the original message to be kept")
	}
}

func TestACommandMovedToTheBackgroundOnAnAccountIsNamedByItsFullSessionID(t *testing.T) {
	credential := harness.Credential{AccountID: "team-01", Key: "key-01"}
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{"team-01": credential}}
	var movedFrom string
	pool := NewPool(PoolOptions{
		Agent: Options{Background: func(_ context.Context, agentSessionID string, _ string, _ harness.MachineProcess) (string, error) {
			movedFrom = agentSessionID
			return "job-1", nil
		}},
		DataRoot: t.TempDir(),
		Accounts: accounts.accounts(),
	})

	pool.accountOptions(credential).Background(context.Background(), "fake-session", "sleep 90", nil)

	if movedFrom != "team-01/fake-session" {
		t.Fatalf("expected the account in the session id, got %q", movedFrom)
	}
	if pool.agentOptions("key-01", t.TempDir()).Background != nil {
		t.Fatal("expected the key checker to move nothing")
	}
}
