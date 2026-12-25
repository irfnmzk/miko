package kiro

import (
	"slices"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestASandboxUsesTheKeyOfItsAccount(t *testing.T) {
	credential := harness.Credential{AccountID: "team-01", Key: "key-01"}
	accounts := &fakeAccounts{usable: map[string]harness.Credential{"team-01": credential}}
	pool, _, _, _ := startFakePool(t, accounts)

	if environment := pool.environmentOf(credential); !slices.Contains(environment, "KIRO_API_KEY=key-01") {
		t.Fatalf("got %v", environment)
	}
	if environment := pool.environmentOf(harness.Credential{}); len(environment) != 0 {
		t.Fatalf("expected the machine's own sign-in, got %v", environment)
	}
}

func TestASandboxOfARemovedAccountCannotBeReached(t *testing.T) {
	accounts := &fakeAccounts{usable: map[string]harness.Credential{"other": {AccountID: "other"}}}
	pool, _, _, _ := startFakePool(t, accounts)

	if _, err := NewCloudSandboxes(pool).Dial(t.Context(), "box-1", "team-01"); err != errAccountUnavailable {
		t.Fatalf("got %v", err)
	}
}
