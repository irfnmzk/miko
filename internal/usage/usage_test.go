package usage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestUsageIsReadOnceAMinuteUnlessAskedFresh(t *testing.T) {
	reads := 0
	now := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC)
	service := New(Options{
		Agent: "Kiro",
		Now:   func() time.Time { return now },
		Read: func(context.Context) (harness.Usage, error) {
			reads++
			return harness.Usage{Plan: "KIRO PRO+", Used: float64(reads), Included: 2000}, nil
		},
	})

	first := service.Current(context.Background(), false)
	cached := service.Current(context.Background(), false)
	fresh := service.Current(context.Background(), true)
	now = now.Add(2 * time.Minute)
	later := service.Current(context.Background(), false)

	if !first.Available || first.Used != 1 || cached.Used != 1 || fresh.Used != 2 || later.Used != 3 {
		t.Fatalf("unexpected reads: %v %v %v %v", first.Used, cached.Used, fresh.Used, later.Used)
	}
}

func TestAFailedReadSaysWhy(t *testing.T) {
	service := New(Options{Agent: "Kiro", Read: func(context.Context) (harness.Usage, error) {
		return harness.Usage{}, errors.New("kiro-cli is not installed")
	}})

	current := service.Current(context.Background(), false)

	if current.Available || current.Problem != "kiro-cli is not installed" || current.Details == nil {
		t.Fatalf("unexpected usage %+v", current)
	}
}

func TestTheBillingMonthEndsOnKirosResetDay(t *testing.T) {
	now := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC)

	fromReset := periodStart("2027-01-01", now)
	fallback := periodStart("", now)

	if fromReset != time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) || fallback != time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("unexpected periods %v and %v", fromReset, fallback)
	}
}
