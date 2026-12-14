package kiro

import (
	"encoding/json"
	"fmt"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	methodCompactionStatus = "_kiro.dev/compaction/status"
	methodMetadata         = "_kiro.dev/metadata"
	loggedPayloadBytes     = 600
	searchDepth            = 3
)

var contextPercentKeys = []string{"contextUsagePercentage", "context_usage_percentage", "usagePercentage", "usage_percentage"}

func (kiro *Kiro) handleContextSignal(method string, params json.RawMessage) bool {
	switch method {
	case methodCompactionStatus:
		kiro.logSignal(method, params)
		kiro.emit(harness.Event{HarnessSessionID: sessionIDOf(params), Kind: harness.EventCompacted})
		return true
	case methodMetadata:
		kiro.logSignal(method, params)
		if percent, found := contextPercentOf(params); found {
			kiro.emit(harness.Event{HarnessSessionID: sessionIDOf(params), Kind: harness.EventContextUsage, ContextPercent: percent})
		}
		return true
	}
	return false
}

func (kiro *Kiro) emit(event harness.Event) {
	if event.HarnessSessionID == "" || kiro.options.Listener == nil {
		return
	}
	kiro.options.Listener(event)
}

func (kiro *Kiro) logSignal(method string, params json.RawMessage) {
	payload := string(params)
	if len(payload) > loggedPayloadBytes {
		payload = payload[:loggedPayloadBytes] + "…"
	}
	fmt.Fprintf(kiro.options.Logs, "%s %s\n", method, payload)
}

func sessionIDOf(params json.RawMessage) string {
	var addressed struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(params, &addressed)
	return addressed.SessionID
}

func contextPercentOf(params json.RawMessage) (float64, bool) {
	var decoded map[string]any
	if err := json.Unmarshal(params, &decoded); err != nil {
		return 0, false
	}
	return findPercent(decoded, searchDepth)
}

func findPercent(values map[string]any, depth int) (float64, bool) {
	for _, key := range contextPercentKeys {
		if number, isNumber := values[key].(float64); isNumber {
			return number, true
		}
	}
	if depth == 0 {
		return 0, false
	}
	for _, value := range values {
		if nested, isObject := value.(map[string]any); isObject {
			if number, found := findPercent(nested, depth-1); found {
				return number, true
			}
		}
	}
	return 0, false
}
