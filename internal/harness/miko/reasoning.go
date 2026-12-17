package miko

import (
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	reasoningOptionID = "reasoningEffort"
	reasoningOff      = "off"
	reasoningOn       = "on"

	thinkingOpenRouter = "openrouter"
	thinkingDeepSeek   = "deepseek"
	thinkingZai        = "zai"
	thinkingQwen       = "qwen"
)

var levelLabels = map[string]string{
	reasoningOff: "Off",
	reasoningOn:  "On",
	"minimal":    "Minimal",
	"low":        "Low",
	"medium":     "Medium",
	"high":       "High",
	"xhigh":      "Extra high",
	"max":        "Max",
}

type openRouterReasoning struct {
	Effort  string `json:"effort,omitempty"`
	Enabled *bool  `json:"enabled,omitempty"`
}

type thinkingSwitch struct {
	Type string `json:"type"`
}

func canReason(model store.EndpointModel) bool {
	return len(model.ReasoningLevels) > 0 || model.ReasoningToggle
}

func reasoningOptions(model store.EndpointModel) []harness.Option {
	if !canReason(model) {
		return []harness.Option{}
	}
	choices := []harness.Choice{}
	if model.ReasoningToggle {
		choices = append(choices, harness.Choice{ID: reasoningOff, Label: levelLabel(reasoningOff)})
	}
	levels := model.ReasoningLevels
	if len(levels) == 0 {
		levels = []string{reasoningOn}
	}
	fallback := defaultLevel(model)
	for _, level := range levels {
		choices = append(choices, harness.Choice{ID: level, Label: levelLabel(level), IsDefault: level == fallback})
	}
	return []harness.Option{{ID: reasoningOptionID, Label: "Reasoning", Choices: choices}}
}

func defaultLevel(model store.EndpointModel) string {
	if len(model.ReasoningLevels) == 0 {
		return reasoningOn
	}
	return model.ReasoningLevels[len(model.ReasoningLevels)/2]
}

func levelLabel(level string) string {
	if label, known := levelLabels[level]; known {
		return label
	}
	if level == "" {
		return level
	}
	return strings.ToUpper(level[:1]) + level[1:]
}

func chosenLevel(model store.EndpointModel, chosen string) string {
	if !canReason(model) {
		return ""
	}
	if chosen == reasoningOff && model.ReasoningToggle {
		return reasoningOff
	}
	for _, level := range model.ReasoningLevels {
		if level == chosen {
			return level
		}
	}
	return defaultLevel(model)
}

func applyReasoning(request *chatRequest, thinking string, level string) {
	if level == "" {
		return
	}
	switch thinking {
	case thinkingOpenRouter:
		request.Reasoning = openRouterSetting(level)
	case thinkingDeepSeek:
		request.Thinking = thinkingFor(level)
		request.ReasoningEffort = effortOnly(level)
	case thinkingZai:
		request.Thinking = thinkingFor(level)
	case thinkingQwen:
		enabled := level != reasoningOff
		request.EnableThinking = &enabled
	default:
		request.ReasoningEffort = effortOnly(level)
	}
}

func openRouterSetting(level string) *openRouterReasoning {
	if level == reasoningOff || level == reasoningOn {
		enabled := level == reasoningOn
		return &openRouterReasoning{Enabled: &enabled}
	}
	return &openRouterReasoning{Effort: level}
}

func thinkingFor(level string) *thinkingSwitch {
	if level == reasoningOff {
		return &thinkingSwitch{Type: "disabled"}
	}
	return &thinkingSwitch{Type: "enabled"}
}

func effortOnly(level string) string {
	if level == reasoningOff || level == reasoningOn {
		return ""
	}
	return level
}
