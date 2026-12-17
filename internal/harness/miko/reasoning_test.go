package miko

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

var deepseekThinker = store.EndpointModel{ModelID: "deepseek-v4-flash", ReasoningLevels: []string{"low", "high", "max"}, ReasoningToggle: true, Interleaved: "reasoning_content"}

func encodedRequest(t *testing.T, thinking string, level string) string {
	t.Helper()
	request := chatRequest{Model: "m"}
	applyReasoning(&request, thinking, level)
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return string(encoded)
}

func TestAReasoningModelOffersOffAndItsLevelsWithTheMiddleOneDefault(t *testing.T) {
	options := reasoningOptions(deepseekThinker)

	if len(options) != 1 || options[0].ID != reasoningOptionID {
		t.Fatalf("expected one reasoning option, got %+v", options)
	}
	var labels []string
	defaultLabel := ""
	for _, choice := range options[0].Choices {
		labels = append(labels, choice.Label)
		if choice.IsDefault {
			defaultLabel = choice.Label
		}
	}
	if strings.Join(labels, ",") != "Off,Low,High,Max" || defaultLabel != "High" {
		t.Fatalf("got %v with default %q", labels, defaultLabel)
	}
}

func TestAToggleOnlyModelOffersOffAndOn(t *testing.T) {
	options := reasoningOptions(store.EndpointModel{ReasoningToggle: true})

	if len(options[0].Choices) != 2 || options[0].Choices[1].ID != reasoningOn || !options[0].Choices[1].IsDefault {
		t.Fatalf("unexpected choices %+v", options[0].Choices)
	}
}

func TestAModelWithoutReasoningHasNoOption(t *testing.T) {
	if len(reasoningOptions(store.EndpointModel{})) != 0 {
		t.Fatalf("expected no options")
	}
}

func TestEachProviderIsAskedForReasoningInItsOwnShape(t *testing.T) {
	cases := []struct {
		thinking string
		level    string
		want     string
	}{
		{thinkingOpenRouter, "high", `"reasoning":{"effort":"high"}`},
		{thinkingOpenRouter, reasoningOff, `"reasoning":{"enabled":false}`},
		{"", "low", `"reasoning_effort":"low"`},
		{thinkingDeepSeek, "max", `"reasoning_effort":"max","thinking":{"type":"enabled"}`},
		{thinkingDeepSeek, reasoningOff, `"thinking":{"type":"disabled"}`},
		{thinkingZai, reasoningOn, `"thinking":{"type":"enabled"}`},
		{thinkingQwen, reasoningOff, `"enable_thinking":false`},
	}
	for _, each := range cases {
		if got := encodedRequest(t, each.thinking, each.level); !strings.Contains(got, each.want) {
			t.Fatalf("%s %s: %s does not contain %s", each.thinking, each.level, got, each.want)
		}
	}
}

func TestAnUnknownChoiceFallsBackToTheModelsDefault(t *testing.T) {
	if chosenLevel(deepseekThinker, "") != "high" || chosenLevel(deepseekThinker, "xhigh") != "high" {
		t.Fatalf("expected the default level")
	}
	if chosenLevel(store.EndpointModel{}, "high") != "" {
		t.Fatalf("a model without reasoning got a level")
	}
}

func TestThinkingIsSentBackOnlyToTheModelThatWroteIt(t *testing.T) {
	own := "planned the fix"
	other := "from another model"
	history := []chatMessage{
		{Role: roleAssistant, Content: textContent("a"), Reasoning: &other, Model: "qwen"},
		{Role: roleAssistant, Content: textContent("b"), Reasoning: &own, Model: "deepseek-v4-flash"},
	}

	messages := requestMessages("system", history, outgoingOptions{replayFrom: replayModel(deepseekThinker)})
	encoded, _ := json.Marshal(messages)

	if !strings.Contains(string(encoded), `"reasoning_content":""`) || !strings.Contains(string(encoded), `"reasoning_content":"planned the fix"`) {
		t.Fatalf("unexpected replay: %s", encoded)
	}
	if strings.Contains(string(encoded), "from another model") || strings.Contains(string(encoded), `"model"`) {
		t.Fatalf("leaked another model's thinking or the model field: %s", encoded)
	}
}

func TestThinkingIsNotSentToModelsThatDoNotNeedIt(t *testing.T) {
	thought := "hmm"
	history := []chatMessage{{Role: roleAssistant, Content: textContent("a"), Reasoning: &thought, Model: "m"}}

	encoded, _ := json.Marshal(requestMessages("system", history, outgoingOptions{}))

	if strings.Contains(string(encoded), "reasoning_content") {
		t.Fatalf("sent thinking: %s", encoded)
	}
}

func TestTheChosenLevelReachesTheRequest(t *testing.T) {
	fixture := newAgentFixture(t, []string{textChunk("ok"), finishChunk("stop")})
	fixture.store.ReplaceEndpointModels(context.Background(), "open", []store.EndpointModel{{
		ModelID: "qwen/coder", Name: "Qwen Coder", ContextLength: 100000, Tools: true, Pinned: true,
		ReasoningLevels: []string{"low", "medium", "high"},
	}})
	sessionID := fixture.newSession(t)
	fixture.agent.Configure(context.Background(), sessionID, harness.Selection{Options: map[string]string{reasoningOptionID: "low"}})

	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "hi"})

	if !strings.Contains(fixture.endpoint.request(0), `"reasoning_effort":"low"`) {
		t.Fatalf("the level was not sent: %s", fixture.endpoint.request(0))
	}
	catalog := fixture.agent.Catalog(context.Background())
	if len(catalog.Models[0].Options) != 1 {
		t.Fatalf("the catalog did not offer reasoning")
	}
}
