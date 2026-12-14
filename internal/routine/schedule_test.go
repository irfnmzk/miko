package routine

import (
	"encoding/json"
	"testing"
	"time"
)

var jakarta = time.FixedZone("WIB", 7*60*60)

func mustParse(t *testing.T, raw string) Schedule {
	t.Helper()
	schedule, err := ParseSchedule(json.RawMessage(raw))
	if err != nil {
		t.Fatalf("parse %s: %v", raw, err)
	}
	return schedule
}

func at(day int, hour int, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, jakarta)
}

func TestTheFourScheduleFormsAreAccepted(t *testing.T) {
	for _, raw := range []string{
		`{"once": "2026-12-20T10:00"}`,
		`{"every": "30m"}`,
		`{"daily": "08:00"}`,
		`{"weekdays": ["Mon", "fri"], "at": "09:30"}`,
	} {
		mustParse(t, raw)
	}
}

func TestBadSchedulesAreRefusedWithAHint(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"daily": "08:00", "every": "1h"}`,
		`{"every": "30s"}`,
		`{"every": "soon"}`,
		`{"daily": "8 am"}`,
		`{"weekdays": ["mon"]}`,
		`{"weekdays": ["someday"], "at": "09:00"}`,
		`{"once": "next friday"}`,
		`"daily"`,
	} {
		if _, err := ParseSchedule(json.RawMessage(raw)); err == nil {
			t.Errorf("%s must be refused", raw)
		}
	}
}

func TestADailyScheduleRunsNextAtItsClockTime(t *testing.T) {
	schedule := mustParse(t, `{"daily": "08:00"}`)

	before, _ := schedule.Next(at(14, 7, 0), jakarta)
	after, _ := schedule.Next(at(14, 8, 0), jakarta)

	if !before.Equal(at(14, 8, 0)) || !after.Equal(at(15, 8, 0)) {
		t.Fatalf("got %v and %v", before, after)
	}
}

func TestAWeekdaySchedulesSkipsOtherDays(t *testing.T) {
	schedule := mustParse(t, `{"weekdays": ["mon", "fri"], "at": "09:30"}`)

	next, _ := schedule.Next(at(15, 10, 0), jakarta)

	if !next.Equal(at(18, 9, 30)) {
		t.Fatalf("expected Friday 18 Dec 09:30, got %v", next)
	}
}

func TestAnEveryScheduleCountsFromTheLastStart(t *testing.T) {
	schedule := mustParse(t, `{"every": "2h"}`)

	next, _ := schedule.Next(at(14, 7, 15), jakarta)

	if !next.Equal(at(14, 9, 15)) {
		t.Fatalf("got %v", next)
	}
}

func TestAOnceScheduleRunsOnceAndThenNever(t *testing.T) {
	schedule := mustParse(t, `{"once": "2026-12-20T10:00"}`)

	first, found := schedule.Next(at(14, 7, 0), jakarta)
	_, again := schedule.Next(at(20, 10, 0), jakarta)

	if !found || !first.Equal(at(20, 10, 0)) || again {
		t.Fatalf("got %v %v %v", first, found, again)
	}
}

func TestSchedulesAreDescribedInPlainWords(t *testing.T) {
	cases := map[string]string{
		`{"daily": "08:00"}`: "Daily 08:00",
		`{"every": "30m"}`:   "Every 30 min",
		`{"every": "6h"}`:    "Every 6 h",
		`{"weekdays": ["fri","mon","tue","wed","thu"], "at": "08:00"}`: "Weekdays 08:00",
		`{"weekdays": ["sat","sun"], "at": "10:00"}`:                   "Weekends 10:00",
		`{"weekdays": ["fri","mon"], "at": "09:30"}`:                   "Mon, Fri 09:30",
		`{"once": "2026-12-20T10:00"}`:                                 "Once, Sun 20 Dec 10:00",
	}
	for raw, want := range cases {
		if got := mustParse(t, raw).Describe(jakarta); got != want {
			t.Errorf("%s: got %q, want %q", raw, got, want)
		}
	}
}
