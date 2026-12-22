package claude

import (
	"encoding/json"
	"sync"
)

type RateWindow struct {
	Kind        string
	Utilization float64
	ResetsAt    int64
	Rejected    bool
}

type rateLimitInfo struct {
	Status         string `json:"status"`
	RateLimitType  string `json:"rateLimitType"`
	ResetsAt       int64  `json:"resetsAt"`
	UnifiedWindows map[string]struct {
		Utilization float64 `json:"utilization"`
		ResetsAt    int64   `json:"resetsAt"`
		Status      string  `json:"status"`
	} `json:"unifiedWindows"`
}

type rateLimits struct {
	mutex   sync.Mutex
	windows map[string]RateWindow
}

func (limits *rateLimits) update(raw json.RawMessage) {
	var info rateLimitInfo
	if json.Unmarshal(raw, &info) != nil {
		return
	}
	limits.mutex.Lock()
	defer limits.mutex.Unlock()
	if limits.windows == nil {
		limits.windows = map[string]RateWindow{}
	}
	for kind, window := range info.UnifiedWindows {
		limits.windows[kind] = RateWindow{Kind: kind, Utilization: window.Utilization, ResetsAt: window.ResetsAt, Rejected: window.Status == "rejected"}
	}
	if info.RateLimitType != "" && len(info.UnifiedWindows) == 0 {
		previous := limits.windows[info.RateLimitType]
		limits.windows[info.RateLimitType] = RateWindow{Kind: info.RateLimitType, Utilization: previous.Utilization, ResetsAt: info.ResetsAt, Rejected: info.Status == "rejected"}
	}
}

func (claude *Claude) RateWindows() []RateWindow {
	claude.limits.mutex.Lock()
	defer claude.limits.mutex.Unlock()
	windows := []RateWindow{}
	for _, window := range claude.limits.windows {
		windows = append(windows, window)
	}
	return windows
}
