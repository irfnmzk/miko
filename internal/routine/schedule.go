package routine

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	onceLayout    = "2006-01-02T15:04"
	clockLayout   = "15:04"
	shortestEvery = time.Minute
)

var weekdayNames = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

var workweek = []string{"mon", "tue", "wed", "thu", "fri"}

type Schedule struct {
	Once     string   `json:"once,omitempty"`
	Every    string   `json:"every,omitempty"`
	Daily    string   `json:"daily,omitempty"`
	Weekdays []string `json:"weekdays,omitempty"`
	At       string   `json:"at,omitempty"`
}

func ParseSchedule(raw json.RawMessage) (Schedule, error) {
	var schedule Schedule
	if err := json.Unmarshal(raw, &schedule); err != nil {
		return Schedule{}, errors.New(`schedule must be an object such as {"daily": "08:00"}`)
	}
	schedule.Weekdays = lowerAll(schedule.Weekdays)
	return schedule, schedule.validate()
}

func lowerAll(values []string) []string {
	lowered := make([]string, 0, len(values))
	for _, value := range values {
		lowered = append(lowered, strings.ToLower(strings.TrimSpace(value)))
	}
	return lowered
}

func (schedule Schedule) validate() error {
	forms := 0
	for _, used := range []bool{schedule.Once != "", schedule.Every != "", schedule.Daily != "", len(schedule.Weekdays) > 0} {
		if used {
			forms++
		}
	}
	if forms != 1 {
		return errors.New(`use exactly one of once, every, daily or weekdays (with at)`)
	}
	switch {
	case schedule.Once != "":
		return checkLayout(schedule.Once, onceLayout, `once must look like "2026-12-20T10:00"`)
	case schedule.Every != "":
		return checkEvery(schedule.Every)
	case schedule.Daily != "":
		return checkLayout(schedule.Daily, clockLayout, `daily must be a time such as "08:00"`)
	}
	return checkWeekdays(schedule.Weekdays, schedule.At)
}

func checkLayout(value string, layout string, message string) error {
	if _, err := time.Parse(layout, value); err != nil {
		return errors.New(message)
	}
	return nil
}

func checkEvery(every string) error {
	interval, err := time.ParseDuration(every)
	if err != nil {
		return errors.New(`every must be minutes or hours such as "30m" or "2h"`)
	}
	if interval < shortestEvery {
		return errors.New("every must be at least 1 minute")
	}
	return nil
}

func checkWeekdays(weekdays []string, at string) error {
	for _, day := range weekdays {
		if !slices.Contains(weekdayNames, day) {
			return fmt.Errorf("unknown weekday %q; use mon, tue, wed, thu, fri, sat or sun", day)
		}
	}
	return checkLayout(at, clockLayout, `weekdays need at, a time such as "09:30"`)
}

func (schedule Schedule) Encode() string {
	encoded, _ := json.Marshal(schedule)
	return string(encoded)
}

func DecodeSchedule(encoded string) Schedule {
	var schedule Schedule
	json.Unmarshal([]byte(encoded), &schedule)
	return schedule
}

func (schedule Schedule) Next(after time.Time, location *time.Location) (time.Time, bool) {
	after = after.In(location)
	switch {
	case schedule.Once != "":
		return nextOnce(schedule.Once, after, location)
	case schedule.Every != "":
		interval, _ := time.ParseDuration(schedule.Every)
		return after.Add(interval), true
	case schedule.Daily != "":
		return nextAtClock(schedule.Daily, weekdayNames, after, location), true
	}
	return nextAtClock(schedule.At, schedule.Weekdays, after, location), true
}

func nextOnce(once string, after time.Time, location *time.Location) (time.Time, bool) {
	when, err := time.ParseInLocation(onceLayout, once, location)
	if err != nil || !when.After(after) {
		return time.Time{}, false
	}
	return when, true
}

func nextAtClock(clock string, days []string, after time.Time, location *time.Location) time.Time {
	parsed, _ := time.Parse(clockLayout, clock)
	for offset := 0; offset <= 7; offset++ {
		day := after.AddDate(0, 0, offset)
		candidate := time.Date(day.Year(), day.Month(), day.Day(), parsed.Hour(), parsed.Minute(), 0, 0, location)
		if candidate.After(after) && slices.Contains(days, weekdayNames[candidate.Weekday()]) {
			return candidate
		}
	}
	return after.AddDate(0, 0, 7)
}

func (schedule Schedule) Describe(location *time.Location) string {
	switch {
	case schedule.Once != "":
		when, err := time.ParseInLocation(onceLayout, schedule.Once, location)
		if err != nil {
			return "Once"
		}
		return "Once, " + when.Format("Mon 2 Jan 15:04")
	case schedule.Every != "":
		return "Every " + describeInterval(schedule.Every)
	case schedule.Daily != "":
		return "Daily " + schedule.Daily
	}
	return describeWeekdays(schedule.Weekdays) + " " + schedule.At
}

func describeInterval(every string) string {
	interval, _ := time.ParseDuration(every)
	if interval%time.Hour == 0 {
		return fmt.Sprintf("%d h", int(interval.Hours()))
	}
	if interval%time.Minute == 0 {
		return fmt.Sprintf("%d min", int(interval.Minutes()))
	}
	return interval.String()
}

func describeWeekdays(weekdays []string) string {
	ordered := orderedWeekdays(weekdays)
	if slices.Equal(ordered, workweek) {
		return "Weekdays"
	}
	if slices.Equal(ordered, []string{"sat", "sun"}) || slices.Equal(ordered, []string{"sun", "sat"}) {
		return "Weekends"
	}
	if len(ordered) == len(weekdayNames) {
		return "Daily"
	}
	names := make([]string, 0, len(ordered))
	for _, day := range ordered {
		names = append(names, strings.ToUpper(day[:1])+day[1:])
	}
	return strings.Join(names, ", ")
}

func orderedWeekdays(weekdays []string) []string {
	ordered := []string{}
	for _, day := range append(weekdayNames[1:], weekdayNames[0]) {
		if slices.Contains(weekdays, day) {
			ordered = append(ordered, day)
		}
	}
	return ordered
}
