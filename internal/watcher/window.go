package watcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	clockLayout   = "15:04"
	minutesPerDay = 24 * 60
)

var weekdayNames = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

var workweek = []string{"mon", "tue", "wed", "thu", "fri"}

type Window struct {
	Between []string `json:"between,omitempty"`
	Days    []string `json:"days,omitempty"`
}

func ParseWindow(between []string, days []string) (Window, error) {
	window := Window{Between: trimAll(between), Days: lowerAll(days)}
	return window, window.validate()
}

func trimAll(values []string) []string {
	trimmed := []string{}
	for _, value := range values {
		trimmed = append(trimmed, strings.TrimSpace(value))
	}
	return trimmed
}

func lowerAll(values []string) []string {
	lowered := []string{}
	for _, value := range values {
		lowered = append(lowered, strings.ToLower(strings.TrimSpace(value)))
	}
	return lowered
}

func (window Window) validate() error {
	if len(window.Between) != 0 && len(window.Between) != 2 {
		return errors.New(`between needs a start and an end, such as ["06:00", "23:00"]`)
	}
	for _, clock := range window.Between {
		if _, err := time.Parse(clockLayout, clock); err != nil {
			return fmt.Errorf(`%q is not a time; use 24-hour times such as "06:00"`, clock)
		}
	}
	if len(window.Between) == 2 && window.Between[0] == window.Between[1] {
		return errors.New("between needs different start and end times; leave it out to watch all day")
	}
	for _, day := range window.Days {
		if !slices.Contains(weekdayNames, day) {
			return fmt.Errorf("unknown day %q; use mon, tue, wed, thu, fri, sat or sun", day)
		}
	}
	return nil
}

func (window Window) IsAlways() bool {
	return len(window.Between) == 0 && len(window.Days) == 0
}

func (window Window) Encode() string {
	encoded, _ := json.Marshal(window)
	return string(encoded)
}

func DecodeWindow(encoded string) Window {
	var window Window
	json.Unmarshal([]byte(encoded), &window)
	return window
}

func (window Window) startAndEnd() (int, int) {
	if len(window.Between) != 2 {
		return 0, minutesPerDay
	}
	return minuteOfDay(window.Between[0]), minuteOfDay(window.Between[1])
}

func minuteOfDay(clock string) int {
	parsed, _ := time.Parse(clockLayout, clock)
	return parsed.Hour()*60 + parsed.Minute()
}

func (window Window) allowsDay(day time.Time) bool {
	return len(window.Days) == 0 || slices.Contains(window.Days, weekdayNames[day.Weekday()])
}

func (window Window) Contains(moment time.Time, location *time.Location) bool {
	moment = moment.In(location)
	start, end := window.startAndEnd()
	minute := moment.Hour()*60 + moment.Minute()
	if start < end {
		return minute >= start && minute < end && window.allowsDay(moment)
	}
	if minute >= start {
		return window.allowsDay(moment)
	}
	return minute < end && window.allowsDay(moment.AddDate(0, 0, -1))
}

func (window Window) NextOpen(after time.Time, location *time.Location) time.Time {
	if window.Contains(after, location) {
		return after
	}
	after = after.In(location)
	start, _ := window.startAndEnd()
	for offset := 0; offset <= 7; offset++ {
		day := after.AddDate(0, 0, offset)
		candidate := time.Date(day.Year(), day.Month(), day.Day(), start/60, start%60, 0, 0, location)
		if candidate.After(after) && window.allowsDay(candidate) {
			return candidate
		}
	}
	return after.AddDate(0, 0, 7)
}

func (window Window) Describe() string {
	parts := []string{}
	if len(window.Between) == 2 {
		parts = append(parts, window.Between[0]+"–"+window.Between[1])
	}
	if len(window.Days) > 0 {
		parts = append(parts, describeDays(window.Days))
	}
	return strings.Join(parts, " · ")
}

func describeDays(days []string) string {
	ordered := []string{}
	for _, day := range append(weekdayNames[1:], weekdayNames[0]) {
		if slices.Contains(days, day) {
			ordered = append(ordered, day)
		}
	}
	if slices.Equal(ordered, workweek) {
		return "weekdays"
	}
	if slices.Equal(ordered, []string{"sat", "sun"}) {
		return "weekends"
	}
	if len(ordered) == len(weekdayNames) {
		return "every day"
	}
	names := []string{}
	for _, day := range ordered {
		names = append(names, strings.ToUpper(day[:1])+day[1:])
	}
	return strings.Join(names, ", ")
}
