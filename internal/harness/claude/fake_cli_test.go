package claude

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

const (
	fakeScenarioVariable = "MIKO_FAKE_CLAUDE"
	fakeLaunchesVariable = "MIKO_FAKE_CLAUDE_LAUNCHES"
)

func TestMain(main *testing.M) {
	if scenario := os.Getenv(fakeScenarioVariable); scenario != "" {
		os.Exit(runFakeCLI(scenario, os.Args[1:]))
	}
	os.Exit(main.Run())
}

type fakeCLI struct {
	scenario string
	output   *json.Encoder
	input    *bufio.Scanner
	total    float64
}

func runFakeCLI(scenario string, arguments []string) int {
	recordLaunch(arguments)
	if len(arguments) >= 2 && arguments[0] == "auth" && arguments[1] == "status" {
		fmt.Println(`{"loggedIn":true,"email":"rina@example.com","subscriptionType":"max"}`)
		return 0
	}
	if scenario == "missing-session" && hasArgument(arguments, "--resume") {
		fmt.Fprintln(os.Stderr, "No conversation found with session ID: 1234")
		return 1
	}
	fake := &fakeCLI{scenario: scenario, output: json.NewEncoder(os.Stdout), input: bufio.NewScanner(os.Stdin)}
	fake.input.Buffer(make([]byte, 1<<20), 1<<24)
	for fake.input.Scan() {
		fake.handle(fake.input.Bytes())
	}
	return 0
}

func recordLaunch(arguments []string) {
	path := os.Getenv(fakeLaunchesVariable)
	if path == "" {
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	encoded, _ := json.Marshal(arguments)
	fmt.Fprintln(file, string(encoded))
}

func hasArgument(arguments []string, wanted string) bool {
	for _, argument := range arguments {
		if argument == wanted {
			return true
		}
	}
	return false
}

type fakeLine struct {
	Type      string          `json:"type"`
	UUID      string          `json:"uuid"`
	RequestID string          `json:"request_id"`
	Request   json.RawMessage `json:"request"`
	Message   json.RawMessage `json:"message"`
}

func (fake *fakeCLI) handle(raw []byte) {
	var line fakeLine
	if json.Unmarshal(raw, &line) != nil {
		return
	}
	if line.Type == "control_request" {
		fake.answerControl(line)
		return
	}
	fake.replay(line)
	fake.answer(line)
}

func (fake *fakeCLI) send(value any) {
	fake.output.Encode(value)
}

func (fake *fakeCLI) replay(line fakeLine) {
	fake.send(map[string]any{"type": "user", "uuid": line.UUID, "isReplay": true, "parent_tool_use_id": nil, "message": json.RawMessage(line.Message)})
}

func (fake *fakeCLI) answerControl(line fakeLine) {
	var request struct {
		Subtype string `json:"subtype"`
	}
	json.Unmarshal(line.Request, &request)
	response := map[string]any{"subtype": "success", "request_id": line.RequestID}
	switch request.Subtype {
	case "initialize":
		response["response"] = fakeInitializeAnswer()
	case "interrupt":
		response["response"] = map[string]any{"still_queued": []string{}, "cancelled": []string{}}
	}
	fake.send(map[string]any{"type": "control_response", "response": response})
	if request.Subtype == "interrupt" && fake.scenario == "stop" {
		fake.send(toolResult("tool-1", "The user doesn't want to proceed with this tool use.", true))
		fake.send(map[string]any{"type": "result", "subtype": "error_during_execution", "is_error": true, "total_cost_usd": fake.total})
	}
}

func fakeInitializeAnswer() map[string]any {
	return map[string]any{
		"commands": []map[string]any{{"name": "compact", "description": "Free up context"}, {"name": "clear", "description": "Clear"}},
		"models": []map[string]any{
			{"value": "default", "resolvedModel": "claude-opus-5-5", "displayName": "Default (recommended)"},
			{"value": "opus", "resolvedModel": "claude-opus-5-5", "displayName": "Opus 5.5", "supportsEffort": true, "supportedEffortLevels": []string{"low", "medium", "high", "xhigh", "max"}},
			{"value": "haiku", "resolvedModel": "claude-haiku-5-5", "displayName": "Haiku 5.5"},
			{"value": "claude-opus-4-6", "resolvedModel": "claude-opus-4-6", "displayName": "Opus 4.6", "overflow": true},
		},
		"account": map[string]any{"email": "rina@example.com", "subscriptionType": "Claude Max"},
	}
}

func (fake *fakeCLI) answer(line fakeLine) {
	switch fake.scenario {
	case "answer", "missing-session":
		fake.answerWithTool()
	case "steer":
		fake.answerAfterSteer()
	case "stop":
		fake.send(assistantToolUse("tool-1", "mcp__computer__bash", `{"command":"sleep 100"}`))
	}
}

func (fake *fakeCLI) answerWithTool() {
	fake.send(messageStart(400))
	fake.send(textDelta("Hel"))
	fake.send(textDelta("lo"))
	fake.send(assistantToolUse("tool-1", "mcp__computer__bash", `{"command":"ls"}`))
	fake.send(toolResult("tool-1", "a.txt", false))
	fake.finish(0.01)
}

func (fake *fakeCLI) answerAfterSteer() {
	fake.send(textDelta("working"))
	if !fake.input.Scan() {
		return
	}
	var steer fakeLine
	json.Unmarshal(fake.input.Bytes(), &steer)
	fake.finish(0.01)
	time.Sleep(50 * time.Millisecond)
	fake.replay(steer)
	fake.send(textDelta("and the steer"))
	fake.finish(0.02)
}

func (fake *fakeCLI) finish(cost float64) {
	fake.total += cost
	fake.send(map[string]any{
		"type": "result", "subtype": "success", "is_error": false, "result": "done", "total_cost_usd": fake.total,
		"modelUsage": map[string]any{"claude-opus-5-5": map[string]any{"contextWindow": 1000}},
	})
}

func messageStart(tokens int) map[string]any {
	return map[string]any{"type": "stream_event", "parent_tool_use_id": nil, "event": map[string]any{
		"type": "message_start", "message": map[string]any{"model": "claude-opus-5-5", "usage": map[string]any{"input_tokens": tokens}},
	}}
}

func textDelta(text string) map[string]any {
	return map[string]any{"type": "stream_event", "parent_tool_use_id": nil, "event": map[string]any{
		"type": "content_block_delta", "delta": map[string]any{"type": "text_delta", "text": text},
	}}
}

func assistantToolUse(id string, name string, input string) map[string]any {
	return map[string]any{"type": "assistant", "parent_tool_use_id": nil, "message": map[string]any{
		"model":   "claude-opus-5-5",
		"content": []map[string]any{{"type": "tool_use", "id": id, "name": name, "input": json.RawMessage(input)}},
	}}
}

func toolResult(id string, text string, failed bool) map[string]any {
	return map[string]any{"type": "user", "parent_tool_use_id": nil, "message": map[string]any{
		"content": []map[string]any{{"type": "tool_result", "tool_use_id": id, "content": text, "is_error": failed}},
	}}
}
