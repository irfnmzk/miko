package codex

import (
	"encoding/json"
	"fmt"
	"sync"
)

type RateWindow struct {
	Kind        string
	UsedPercent float64
	ResetsAt    int64
}

type rateLimits struct {
	mutex   sync.Mutex
	windows map[string]RateWindow
}

func (limits *rateLimits) updateFrom(raw json.RawMessage) {
	var notice rateLimitsNotice
	if json.Unmarshal(raw, &notice) != nil {
		return
	}
	limits.update(notice.RateLimits)
}

func (limits *rateLimits) update(snapshot rateLimitSnapshot) {
	if snapshot.LimitID != "" && snapshot.LimitID != codexLimitID {
		return
	}
	limits.mutex.Lock()
	defer limits.mutex.Unlock()
	limits.windows = map[string]RateWindow{}
	for _, window := range []*rateWindow{snapshot.Primary, snapshot.Secondary} {
		if window == nil {
			continue
		}
		kind := windowKind(window.WindowDurationMins)
		limits.windows[kind] = RateWindow{Kind: kind, UsedPercent: window.UsedPercent, ResetsAt: window.ResetsAt}
	}
}

func (limits *rateLimits) all() []RateWindow {
	limits.mutex.Lock()
	defer limits.mutex.Unlock()
	windows := []RateWindow{}
	for _, window := range limits.windows {
		windows = append(windows, window)
	}
	return windows
}

func windowKind(minutes int) string {
	switch minutes {
	case 300:
		return "five_hour"
	case 7 * 24 * 60:
		return "seven_day"
	case 30 * 24 * 60:
		return "thirty_day"
	}
	return fmt.Sprintf("%d_minute", minutes)
}
