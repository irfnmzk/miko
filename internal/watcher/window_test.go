package watcher

import (
	"testing"
	"time"
)

var jakarta = time.FixedZone("WIB", 7*60*60)

func at(day int, hour int, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, jakarta)
}

func mustWindow(t *testing.T, between []string, days []string) Window {
	t.Helper()
	window, err := ParseWindow(between, days)
	if err != nil {
		t.Fatalf("parse window: %v", err)
	}
	return window
}

func TestAWindowWithNoHoursOrDaysIsAlwaysOpen(t *testing.T) {
	window := mustWindow(t, nil, nil)

	if !window.Contains(at(14, 3, 0), jakarta) || !window.IsAlways() {
		t.Fatal("an empty window must always be open")
	}
}

func TestADaytimeWindowIsClosedAtNight(t *testing.T) {
	window := mustWindow(t, []string{"06:00", "23:00"}, nil)

	if window.Contains(at(14, 2, 0), jakarta) || window.Contains(at(14, 23, 0), jakarta) {
		t.Fatal("02:00 and 23:00 are outside 06:00–23:00")
	}
	if !window.Contains(at(14, 6, 0), jakarta) {
		t.Fatal("06:00 is inside 06:00–23:00")
	}
}

func TestAWindowCanCrossMidnight(t *testing.T) {
	window := mustWindow(t, []string{"22:00", "06:00"}, nil)

	if !window.Contains(at(14, 23, 30), jakarta) || !window.Contains(at(15, 5, 59), jakarta) {
		t.Fatal("23:30 and 05:59 are inside 22:00–06:00")
	}
	if window.Contains(at(15, 12, 0), jakarta) {
		t.Fatal("noon is outside 22:00–06:00")
	}
}

func TestTheNightAfterAnAllowedDayBelongsToThatDay(t *testing.T) {
	window := mustWindow(t, []string{"22:00", "06:00"}, []string{"fri"})

	if !window.Contains(at(19, 3, 0), jakarta) {
		t.Fatal("Saturday 03:00 belongs to Friday's night window")
	}
	if window.Contains(at(18, 3, 0), jakarta) {
		t.Fatal("Friday 03:00 belongs to Thursday's night, which is not allowed")
	}
}

func TestNextOpenSkipsToTheMorning(t *testing.T) {
	window := mustWindow(t, []string{"06:00", "23:00"}, nil)

	next := window.NextOpen(at(14, 23, 30), jakarta)

	if !next.Equal(at(15, 6, 0)) {
		t.Fatalf("expected 06:00 the next day, got %v", next)
	}
}

func TestNextOpenSkipsTheWeekendForAWorkweekWindow(t *testing.T) {
	window := mustWindow(t, []string{"09:00", "17:00"}, []string{"mon", "tue", "wed", "thu", "fri"})

	next := window.NextOpen(at(18, 18, 0), jakarta)

	if !next.Equal(at(21, 9, 0)) {
		t.Fatalf("expected Monday 09:00, got %v", next)
	}
}

func TestNextOpenKeepsAMomentAlreadyInside(t *testing.T) {
	window := mustWindow(t, []string{"06:00", "23:00"}, nil)

	if !window.NextOpen(at(14, 10, 0), jakarta).Equal(at(14, 10, 0)) {
		t.Fatal("a moment inside the window is already open")
	}
}

func TestBadWindowsAreRefused(t *testing.T) {
	cases := []struct {
		between []string
		days    []string
	}{
		{[]string{"06:00"}, nil},
		{[]string{"6am", "11pm"}, nil},
		{[]string{"06:00", "06:00"}, nil},
		{nil, []string{"someday"}},
	}
	for _, each := range cases {
		if _, err := ParseWindow(each.between, each.days); err == nil {
			t.Fatalf("expected %v %v to be refused", each.between, each.days)
		}
	}
}

func TestAWindowDescribesItselfInPlainWords(t *testing.T) {
	window := mustWindow(t, []string{"06:00", "23:00"}, []string{"FRI", "mon", "tue", "wed", "thu"})

	if got := window.Describe(); got != "06:00–23:00 · weekdays" {
		t.Fatalf("got %q", got)
	}
}
