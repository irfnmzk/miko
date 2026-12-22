package codex

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

const (
	fakeScenarioVariable = "MIKO_FAKE_CODEX"
	fakeRecordVariable   = "MIKO_FAKE_CODEX_RECORD"
)

func TestMain(main *testing.M) {
	if scenario := os.Getenv(fakeScenarioVariable); scenario != "" {
		os.Exit(runFakeCLI(scenario, os.Args[1:]))
	}
	os.Exit(main.Run())
}

func runFakeCLI(scenario string, arguments []string) int {
	command := strings.Join(arguments, " ")
	switch {
	case strings.HasPrefix(command, "login status"):
		fmt.Println("Logged in using ChatGPT")
		return 0
	case strings.HasPrefix(command, "debug models"):
		fmt.Println(`{"models":[{"slug":"gpt-6-luna","apply_patch_tool_type":"freeform","tool_mode":"code_mode_only","multi_agent_version":"v2","experimental_supported_tools":["clock"],"supports_search_tool":true,"keep":"me"}]}`)
		return 0
	case strings.HasPrefix(command, "debug prompt-input"):
		fmt.Println(fakePromptInput(scenario))
		return 0
	case strings.HasPrefix(command, "mcp list"):
		fmt.Println(`[{"name":"usersrv","enabled":true}]`)
		return 0
	case strings.HasPrefix(command, "app-server"):
		record(map[string]any{"launch": arguments})
		fake := &fakeServer{scenario: scenario, output: json.NewEncoder(os.Stdout), input: bufio.NewScanner(os.Stdin)}
		fake.input.Buffer(make([]byte, 1<<20), 1<<24)
		fake.serve()
		return 0
	}
	fmt.Fprintln(os.Stderr, "unknown command", command)
	return 2
}

func fakePromptInput(scenario string) string {
	tools := `[{"type":"namespace","name":"message_user"}]`
	if scenario == "own-tools" {
		tools = `[{"type":"namespace","name":"message_user"},{"type":"function","name":"exec_command"}]`
	}
	return `[{"type":"message","role":"developer"},{"type":"additional_tools","tools":` + tools + `}]`
}

func record(value any) {
	path := os.Getenv(fakeRecordVariable)
	if path == "" {
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	encoded, _ := json.Marshal(value)
	fmt.Fprintln(file, string(encoded))
}

type fakeServer struct {
	scenario string
	output   *json.Encoder
	input    *bufio.Scanner
}

type fakeMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func (fake *fakeServer) serve() {
	for fake.input.Scan() {
		var message fakeMessage
		if json.Unmarshal(fake.input.Bytes(), &message) != nil || len(message.ID) == 0 {
			continue
		}
		record(map[string]any{"method": message.Method, "params": message.Params})
		fake.answer(message)
	}
}

func (fake *fakeServer) reply(id json.RawMessage, result any) {
	fake.output.Encode(map[string]any{"id": id, "result": result})
}

func (fake *fakeServer) fail(id json.RawMessage, text string) {
	fake.output.Encode(map[string]any{"id": id, "error": map[string]any{"code": -32600, "message": text}})
}

func (fake *fakeServer) notify(method string, params map[string]any) {
	params["threadId"] = "thread-1"
	fake.output.Encode(map[string]any{"method": method, "params": params})
}

func (fake *fakeServer) answer(message fakeMessage) {
	switch message.Method {
	case methodInitialize:
		fake.reply(message.ID, map[string]any{"userAgent": "miko/0.179.0"})
	case methodThreadStart:
		fake.reply(message.ID, map[string]any{"thread": map[string]any{"id": "thread-1"}})
	case methodThreadResume:
		if fake.scenario == "lost-thread" {
			fake.fail(message.ID, "no rollout found for thread id thread-1")
			return
		}
		fake.reply(message.ID, map[string]any{"thread": map[string]any{"id": "thread-1"}})
	case methodTurnStart:
		fake.reply(message.ID, map[string]any{"turn": map[string]any{"id": "turn-1", "status": "inProgress"}})
		fake.runTurn()
	case methodTurnInterrupt:
		fake.reply(message.ID, map[string]any{})
		fake.notify(noticeItemCompleted, map[string]any{"item": mcpCall("failed", nil)})
		fake.notify(noticeTurnCompleted, map[string]any{"turn": map[string]any{"id": "turn-1", "status": "interrupted"}})
	case methodCompactStart:
		fake.reply(message.ID, map[string]any{})
		fake.notify(noticeTurnStarted, map[string]any{"turn": map[string]any{"id": "turn-2"}})
		fake.notify(noticeItemCompleted, map[string]any{"item": map[string]any{"type": "contextCompaction", "id": "c1"}})
		fake.notify(noticeTurnCompleted, map[string]any{"turn": map[string]any{"id": "turn-2", "status": "completed"}})
	case methodModelList:
		fake.reply(message.ID, fakeModels())
	case methodAccountRead:
		fake.reply(message.ID, map[string]any{"account": map[string]any{"type": "chatgpt", "email": "rina@example.com", "planType": "plus"}})
	case methodRateLimitsRead:
		fake.reply(message.ID, map[string]any{"rateLimits": map[string]any{"limitId": "codex", "primary": map[string]any{"usedPercent": 12, "windowDurationMins": 300, "resetsAt": 1800000000}, "secondary": map[string]any{"usedPercent": 40, "windowDurationMins": 10080, "resetsAt": 1800500000}}})
	default:
		fake.reply(message.ID, map[string]any{})
	}
}

func (fake *fakeServer) runTurn() {
	fake.notify(noticeTurnStarted, map[string]any{"turn": map[string]any{"id": "turn-1"}})
	switch fake.scenario {
	case "stop":
		fake.notify(noticeItemStarted, map[string]any{"item": mcpCall("inProgress", nil)})
	case "fail":
		fake.notify(noticeTurnCompleted, map[string]any{"turn": map[string]any{"id": "turn-1", "status": "failed", "error": map[string]any{"message": "The 'gpt-6.3-astra' model is not supported when using Codex with a ChatGPT account."}}})
	case "steer", "lost-steer":
		fake.notify(noticeMessageDelta, map[string]any{"delta": "working"})
		fake.awaitSteer()
	default:
		fake.answerWithTool()
	}
}

func (fake *fakeServer) answerWithTool() {
	fake.notify(noticeReasoningDelta, map[string]any{"delta": "thinking"})
	fake.notify(noticeMessageDelta, map[string]any{"delta": "Hel"})
	fake.notify(noticeMessageDelta, map[string]any{"delta": "lo"})
	fake.notify(noticeItemStarted, map[string]any{"item": mcpCall("inProgress", nil)})
	fake.notify(noticeItemCompleted, map[string]any{"item": mcpCall("completed", map[string]any{"content": []map[string]any{{"type": "text", "text": "a.txt"}}})})
	fake.notify(noticePlanUpdated, map[string]any{"plan": []map[string]any{{"step": "List files", "status": "inProgress"}}})
	fake.notify(noticeTokenUsage, map[string]any{"tokenUsage": map[string]any{"total": map[string]any{"totalTokens": 300}, "last": map[string]any{"totalTokens": 300}, "modelContextWindow": 1000}})
	fake.notify(noticeTokenUsage, map[string]any{"tokenUsage": map[string]any{"total": map[string]any{"totalTokens": 700}, "last": map[string]any{"totalTokens": 400}, "modelContextWindow": 1000}})
	fake.notify(noticeTurnCompleted, map[string]any{"turn": map[string]any{"id": "turn-1", "status": "completed"}})
}

func (fake *fakeServer) awaitSteer() {
	for fake.input.Scan() {
		var message fakeMessage
		if json.Unmarshal(fake.input.Bytes(), &message) != nil || message.Method != methodTurnSteer {
			continue
		}
		record(map[string]any{"method": message.Method, "params": message.Params})
		fake.reply(message.ID, map[string]any{"turnId": "turn-1"})
		var steer turnSteerParams
		json.Unmarshal(message.Params, &steer)
		if fake.scenario == "steer" {
			fake.notify(noticeItemStarted, map[string]any{"item": map[string]any{"type": "userMessage", "id": "u2", "clientId": steer.ClientUserMessageID}})
			fake.notify(noticeMessageDelta, map[string]any{"delta": " and the steer"})
		}
		fake.notify(noticeTurnCompleted, map[string]any{"turn": map[string]any{"id": "turn-1", "status": "completed"}})
		return
	}
}

func mcpCall(status string, result any) map[string]any {
	return map[string]any{"type": "mcpToolCall", "id": "call-1", "server": "computer", "tool": "bash", "status": status, "arguments": map[string]any{"command": "ls"}, "result": result}
}

func fakeModels() map[string]any {
	return map[string]any{"data": []map[string]any{
		{"id": "gpt-6-luna", "displayName": "GPT-6-Luna", "isDefault": true, "defaultReasoningEffort": "medium", "inputModalities": []string{"text", "image"}, "supportedReasoningEfforts": []map[string]any{{"reasoningEffort": "low", "description": "Fast"}, {"reasoningEffort": "medium", "description": "Balanced"}, {"reasoningEffort": "xhigh", "description": "Deepest"}}},
		{"id": "codex-auto-review", "displayName": "Auto review", "hidden": true},
	}}
}
