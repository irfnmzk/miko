package kiro

import (
	"encoding/json"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	sessionInfoUpdate  = "session_info_update"
	infoContextUsage   = "context_usage"
	infoCompacted      = "summarization_completed"
	infoTurnCompletion = "turn_completion"
	creditUnit         = "credit"
)

type sessionInfo struct {
	SessionUpdate string `json:"sessionUpdate"`
	Meta          struct {
		Kiro struct {
			Kind                string   `json:"kind"`
			UsagePercentage     *float64 `json:"usagePercentage"`
			PromptTurnSummaries []struct {
				Unit  string  `json:"unit"`
				Usage float64 `json:"usage"`
			} `json:"promptTurnSummaries"`
		} `json:"kiro"`
	} `json:"_meta"`
}

func sessionInfoEvent(sessionID string, update json.RawMessage) (harness.Event, bool) {
	var info sessionInfo
	if json.Unmarshal(update, &info) != nil || info.SessionUpdate != sessionInfoUpdate {
		return harness.Event{}, false
	}
	kiro := info.Meta.Kiro
	event := harness.Event{HarnessSessionID: sessionID}
	switch {
	case kiro.Kind == infoContextUsage && kiro.UsagePercentage != nil:
		event.Kind = harness.EventContextUsage
		event.ContextPercent = *kiro.UsagePercentage
	case kiro.Kind == infoCompacted:
		event.Kind = harness.EventCompacted
	case kiro.Kind == infoTurnCompletion || len(kiro.PromptTurnSummaries) > 0:
		event.Kind = harness.EventTurnCost
		for _, summary := range kiro.PromptTurnSummaries {
			if summary.Unit == creditUnit {
				event.Credits += summary.Usage
			}
		}
	default:
		return harness.Event{}, false
	}
	return event, true
}
