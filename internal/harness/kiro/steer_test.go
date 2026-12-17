package kiro

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestOnlySteeredMessagesKiroNeverTookComeBack(t *testing.T) {
	kiro, _, _ := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	if err := kiro.Steer(ctx, sessionID, "use the other branch"); err != nil {
		t.Fatalf("steer: %v", err)
	}
	if err := kiro.Steer(ctx, sessionID, "one late detail"); err != nil {
		t.Fatalf("steer: %v", err)
	}
	untaken := kiro.TakeBackSteers(ctx, sessionID)
	again := kiro.TakeBackSteers(ctx, sessionID)

	if len(untaken) != 1 || untaken[0] != "one late detail" || len(again) != 0 {
		t.Fatalf("expected only the late message back once, got %v then %v", untaken, again)
	}
}
