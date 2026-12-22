package store

import (
	"context"
	"testing"
)

func TestSpendLimitsMigrationKeepsKiroAndMikoLimits(t *testing.T) {
	store := openStoreBefore(t, "migrations/048_harness_spend_limits.sql")
	ctx := context.Background()
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO members (id, name, role, credit_limit, dollar_limit, created_at, updated_at) VALUES
		 ('rina', 'Rina', 'member', 50, 12.5, '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z'),
		 ('budi', 'Budi', 'member', 0, 0, '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')`)
	if err != nil {
		t.Fatalf("seed members: %v", err)
	}

	if err := store.migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	rina, err := store.MemberSpendLimits(ctx, "rina")
	if err != nil {
		t.Fatalf("read rina's limits: %v", err)
	}
	if rina["kiro"] != 50 || rina["miko"] != 12.5 || len(rina) != 2 {
		t.Errorf("rina's limits = %v, want kiro 50 and miko 12.5", rina)
	}
	budi, err := store.MemberSpendLimits(ctx, "budi")
	if err != nil {
		t.Fatalf("read budi's limits: %v", err)
	}
	if len(budi) != 0 {
		t.Errorf("budi's limits = %v, want none", budi)
	}
}
