package member

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type fixture struct {
	service *Service
	store   *store.Store
	owner   context.Context
	rina    context.Context
	now     *time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	now := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	test := fixture{store: database, now: &now}
	test.service = NewService(Options{Store: database, Now: func() time.Time { return *test.now }})
	test.owner = test.add(t, "irfan", "Irfan", store.RoleOwner)
	test.rina = test.add(t, "rina", "Rina", store.RoleMember)
	return test
}

func (test fixture) add(t *testing.T, id string, name string, role string) context.Context {
	t.Helper()
	limits := store.DefaultMemberLimits
	person := store.Member{ID: id, Name: name, Role: role, BotLimit: limits.BotLimit, CPULimit: limits.CPULimit,
		MemoryLimitMB: limits.MemoryLimitMB, ComputerLimit: limits.ComputerLimit, CreatedAt: *test.now, UpdatedAt: *test.now}
	if err := test.store.CreateMember(context.Background(), person); err != nil {
		t.Fatalf("create member: %v", err)
	}
	return WithCurrent(context.Background(), person)
}

func (test fixture) spend(t *testing.T, memberID string, credits float64) {
	t.Helper()
	cost := store.TurnCost{SessionID: "chat", MemberID: memberID, Unit: store.UnitCredits, Amount: credits, CreatedAt: *test.now}
	if err := test.store.AddTurnCost(context.Background(), cost); err != nil {
		t.Fatalf("add turn cost: %v", err)
	}
}

func TestAMemberIsStoppedAtTheirMonthlyCreditLimit(t *testing.T) {
	test := newFixture(t)
	test.service.SetLimits(test.owner, "rina", api.UpdateMemberLimitsRequest{Credits: 10, Bots: 5, CPUs: 2, MemoryMB: 4096, Computers: 1})
	test.spend(t, "rina", 9)
	if err := test.service.CheckSpend(context.Background(), "rina", store.UnitCredits); err != nil {
		t.Fatalf("expected room left, got %v", err)
	}

	test.spend(t, "rina", 1)

	if err := test.service.CheckSpend(context.Background(), "rina", store.UnitCredits); err == nil {
		t.Fatal("expected the limit to stop the member")
	}
}

func TestCreditsFromLastMonthDoNotCount(t *testing.T) {
	test := newFixture(t)
	test.service.SetLimits(test.owner, "rina", api.UpdateMemberLimitsRequest{Credits: 10, Bots: 5, CPUs: 2, MemoryMB: 4096, Computers: 1})
	test.spend(t, "rina", 50)

	*test.now = test.now.AddDate(0, 1, 0)

	if err := test.service.CheckSpend(context.Background(), "rina", store.UnitCredits); err != nil {
		t.Fatalf("expected a fresh month, got %v", err)
	}
}

func TestTheOwnerHasNoLimits(t *testing.T) {
	test := newFixture(t)
	test.spend(t, "irfan", 1000)

	if err := test.service.CheckSpend(context.Background(), "irfan", store.UnitCredits); err != nil {
		t.Fatalf("expected no credit limit, got %v", err)
	}
	me, _ := test.service.Me(test.owner)
	if !me.Limits.Unlimited {
		t.Fatalf("expected the owner shown as unlimited, got %+v", me.Limits)
	}
}

func TestOnlyTheOwnerChangesLimits(t *testing.T) {
	test := newFixture(t)

	err := test.service.SetLimits(test.rina, "rina", api.UpdateMemberLimitsRequest{Credits: 999})

	if !errors.Is(err, ErrOwnerOnly) {
		t.Fatalf("expected owner only, got %v", err)
	}
}

func TestMembersSeeNamesButOnlyTheOwnerSeesLimits(t *testing.T) {
	test := newFixture(t)

	asMember, _ := test.service.List(test.rina)
	asOwner, _ := test.service.List(test.owner)

	if len(asMember) != 2 || asMember[0].Limits != nil || asMember[1].Name != "Rina" || !asMember[1].Me {
		t.Fatalf("expected names only for a member, got %+v", asMember)
	}
	if asOwner[1].Limits == nil || asOwner[1].Limits.Bots != 5 {
		t.Fatalf("expected limits for the owner, got %+v", asOwner)
	}
}

func TestTwoMembersCannotShareAName(t *testing.T) {
	test := newFixture(t)

	err := test.service.Rename(test.rina, " irfan ")

	if err == nil {
		t.Fatal("expected the name to be taken")
	}
}

func TestRemovingAMemberRunsTheCleanupAndSignsThemOut(t *testing.T) {
	test := newFixture(t)
	cleaned := ""
	test.service.SetRemover(func(_ context.Context, memberID string) error {
		cleaned = memberID
		return nil
	})
	test.store.CreateAuthSession(context.Background(), store.AuthSession{ID: "phone", TokenHash: "hash", MemberID: "rina", CreatedAt: *test.now, LastSeenAt: *test.now})

	if err := test.service.Remove(test.owner, "rina"); err != nil {
		t.Fatalf("remove: %v", err)
	}

	if cleaned != "rina" {
		t.Fatalf("expected the cleanup for rina, got %q", cleaned)
	}
	if _, err := test.store.AuthSession(context.Background(), "phone"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected the device signed out, got %v", err)
	}
	if _, err := test.service.Find(context.Background(), "rina"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected the member gone, got %v", err)
	}
}

func TestTheOwnerCannotBeRemoved(t *testing.T) {
	test := newFixture(t)

	if err := test.service.Remove(test.owner, "irfan"); err == nil {
		t.Fatal("expected the owner to stay")
	}
}
