package antigravity

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

const (
	fakeScenarioVariable = "MIKO_FAKE_AGY"
	fakeRecordVariable   = "MIKO_FAKE_AGY_RECORD"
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
	case command == "login --status":
		if scenario == "signed-out" {
			fmt.Println("Not signed in.")
			return 1
		}
		fmt.Println("Signed in as rina@example.com (Google OAuth).")
		return 0
	case command == "models":
		fmt.Println("Fetching available models...")
		fmt.Println("gemini-helium-high\tGemini Helium (High)")
		fmt.Println("gemini-helium-low\tGemini Helium (Low)")
		fmt.Println("gemini-4-hydrogen-xhigh\tGemini Hydrogen (XHigh)")
		return 0
	case command == "usage --json":
		fmt.Println(`{"command":{"data":{"groups":[{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":0.75,"reset_time":"2026-12-29T07:09:23Z"}]}]}}}`)
		return 0
	case strings.HasPrefix(command, "acp"):
		record(map[string]any{"launch": arguments, "geminiHome": os.Getenv("GEMINI_HOME"), "apiKey": os.Getenv("GEMINI_API_KEY")})
		fake := &fakeAgent{scenario: scenario, output: json.NewEncoder(os.Stdout), input: bufio.NewScanner(os.Stdin)}
		fake.input.Buffer(make([]byte, 1<<20), 1<<24)
		fake.serve()
		return 0
	}
	fmt.Fprintln(os.Stderr, "unknown command", command)
	return 2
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

type fakeAgent struct {
	scenario string
	output   *json.Encoder
	input    *bufio.Scanner
}

type fakeMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func (fake *fakeAgent) next() (fakeMessage, bool) {
	for fake.input.Scan() {
		var message fakeMessage
		if json.Unmarshal(fake.input.Bytes(), &message) != nil || message.Method == "" {
			continue
		}
		record(map[string]any{"method": message.Method, "params": message.Params})
		return message, true
	}
	return fakeMessage{}, false
}

func (fake *fakeAgent) serve() {
	for {
		message, open := fake.next()
		if !open {
			return
		}
		fake.answer(message)
	}
}

func (fake *fakeAgent) reply(id json.RawMessage, result any) {
	fake.output.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func (fake *fakeAgent) update(update map[string]any) {
	fake.output.Encode(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": "agy-1", "update": update}})
}

func (fake *fakeAgent) answer(message fakeMessage) {
	switch message.Method {
	case "initialize":
		fake.reply(message.ID, map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{"loadSession": true}})
	case "session/new":
		fake.reply(message.ID, map[string]any{"sessionId": "agy-1", "configOptions": fakeConfigOptions(), "_meta": map[string]any{"antigravity": map[string]any{"tier": map[string]any{"name": "Antigravity Starter Quota"}}}})
	case "session/resume":
		if fake.scenario == "lost-session" {
			fake.output.Encode(map[string]any{"jsonrpc": "2.0", "id": message.ID, "error": map[string]any{"code": -32602, "message": "conversation not found"}})
			return
		}
		fake.reply(message.ID, map[string]any{"configOptions": fakeConfigOptions()})
	case "session/prompt":
		fake.prompt(message)
	case "session/cancel":
	default:
		if len(message.ID) > 0 {
			fake.reply(message.ID, map[string]any{})
		}
	}
}

func fakeConfigOptions() []map[string]any {
	return []map[string]any{
		{"id": "model", "currentValue": "gemini-helium"},
		{"id": "thought_level", "currentValue": "high"},
	}
}

func (fake *fakeAgent) prompt(message fakeMessage) {
	switch fake.scenario {
	case "steer":
		fake.answerAfterSteer(message)
	case "stop":
		fake.update(toolCall("tool_call", "in_progress", nil))
		for {
			next, open := fake.next()
			if !open || next.Method == "session/cancel" {
				break
			}
		}
		fake.reply(message.ID, map[string]any{"stopReason": "cancelled"})
	default:
		fake.answerWithTool()
		fake.reply(message.ID, map[string]any{"stopReason": "end_turn", "usage": map[string]any{"totalTokens": 500}})
	}
}

func (fake *fakeAgent) answerWithTool() {
	fake.update(map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]any{"type": "text", "text": "thinking"}})
	fake.update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": "Hel"}})
	fake.update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": "lo"}})
	fake.update(toolCall("tool_call", "pending", nil))
	fake.update(toolCall("tool_call_update", "completed", "a.txt"))
	fake.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": "call-2", "name": "update_steps", "status": "completed", "args": map[string]any{"steps": []map[string]any{{"title": "List files", "status": "done"}, {"title": "Report", "status": "in_progress"}}}})
	fake.update(map[string]any{"sessionUpdate": "usage_update", "used": 400, "size": 1000})
}

func (fake *fakeAgent) answerAfterSteer(first fakeMessage) {
	fake.update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": "working"}})
	for {
		steer, open := fake.next()
		if !open {
			return
		}
		if steer.Method != "session/prompt" {
			continue
		}
		fake.reply(first.ID, map[string]any{"stopReason": "end_turn", "usage": map[string]any{"totalTokens": 100}})
		fake.update(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": " and the steer"}})
		fake.reply(steer.ID, map[string]any{"stopReason": "end_turn", "usage": map[string]any{"totalTokens": 50}})
		return
	}
}

func toolCall(kind string, status string, output any) map[string]any {
	update := map[string]any{"sessionUpdate": kind, "toolCallId": "call-1", "name": "mcp_computer_bash", "status": status, "title": "Run mcp_computer_bash", "args": map[string]any{"command": "ls", "toolSummary": "List the folder"}}
	if output != nil {
		update["rawOutput"] = output
	}
	return update
}
