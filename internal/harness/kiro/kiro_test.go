package kiro

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	fakeAgentVariable       = "MIKO_FAKE_ACP_AGENT"
	fakeBlockPromptVariable = "MIKO_FAKE_BLOCK_PROMPT"
	fakeClosePromptVariable = "MIKO_FAKE_CLOSE_PROMPT_FILE"
	fakePromptLogVariable   = "MIKO_FAKE_PROMPT_LOG"
	skipToolsVariable       = "MIKO_FAKE_SKIPS_TOOLS"
	spentKey                = "spent-key"
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeAgentVariable) == "1" && len(os.Args) > 2 && os.Args[1] == "chat" && os.Args[2] == "--list-models" {
		fmt.Print(`{"models":[{"model_id":"auto","model_name":"Auto","rate_multiplier":1},{"model_id":"claude-opus-5.5","model_name":"Claude Opus 5.5","rate_multiplier":2.2},{"model_id":"glm-5"}],"default_model":"auto"}`)
		os.Exit(0)
	}
	if os.Getenv(fakeAgentVariable) == "1" {
		runFakeAgent()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runFakeAgent() {
	input := bufio.NewReader(os.Stdin)
	write := func(message map[string]any) {
		encoded, _ := json.Marshal(message)
		os.Stdout.Write(append(encoded, '\n'))
	}
	update := func(sessionID string, fields map[string]any) {
		write(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": sessionID, "update": fields}})
	}
	chunk := func(sessionID string, text string) {
		update(sessionID, map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": text}})
	}
	steerCount := 0
	queuedSteers := []string{}
	for {
		line, err := input.ReadBytes('\n')
		if err != nil {
			return
		}
		var message struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Params struct {
				Capabilities json.RawMessage  `json:"clientCapabilities"`
				SessionID    string           `json:"sessionId"`
				ConfigID     string           `json:"configId"`
				Value        string           `json:"value"`
				Message      string           `json:"message"`
				Meta         json.RawMessage  `json:"_meta"`
				MCPServers   []fakeToolServer `json:"mcpServers"`
				Prompt       []struct {
					Type     string `json:"type"`
					Text     string `json:"text"`
					MimeType string `json:"mimeType"`
				} `json:"prompt"`
			} `json:"params"`
		}
		json.Unmarshal(line, &message)
		reply := func(result any) {
			write(map[string]any{"jsonrpc": "2.0", "id": message.ID, "result": result})
		}
		switch message.Method {
		case "initialize":
			fmt.Fprintf(os.Stderr, "client capabilities %s\n", message.Params.Capabilities)
			fmt.Fprintf(os.Stderr, "account key=%s data=%s\n", os.Getenv("KIRO_API_KEY"), os.Getenv("XDG_DATA_HOME"))
			reply(map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{"loadSession": true}})
		case "session/new":
			fmt.Fprintf(os.Stderr, "new session meta %s\n", message.Params.Meta)
			reply(map[string]any{"sessionId": "fake-session", "configOptions": fakeConfig.options()})
		case "_kiro/config/template":
			reply(map[string]any{"configOptions": fakeConfig.options()})
		case "session/set_config_option":
			fmt.Fprintf(os.Stderr, "set %s=%s\n", message.Params.ConfigID, message.Params.Value)
			fakeConfig.set(message.Params.ConfigID, message.Params.Value)
			reply(map[string]any{"configOptions": fakeConfig.options()})
			if message.Params.ConfigID == "model" {
				update(message.Params.SessionID, map[string]any{"sessionUpdate": "config_option_update", "configOptions": fakeConfig.options()})
			}
		case "_session/steer":
			steerCount++
			messageID := fmt.Sprintf("steer-%d", steerCount)
			if strings.Contains(message.Params.Message, "late") {
				queuedSteers = append(queuedSteers, messageID)
			}
			reply(map[string]any{"queued": true, "messageId": messageID})
		case "_session/steer/clear":
			reply(map[string]any{"cleared": true, "messageIds": queuedSteers})
			queuedSteers = nil
		case "_kiro/session/compact":
			fmt.Fprintf(os.Stderr, "compact %s\n", message.Params.SessionID)
			reply(map[string]any{"success": true})
		case "session/load":
			if os.Getenv(skipToolsVariable) != "1" {
				visitToolServers(message.Params.MCPServers)
			}
			chunk(message.Params.SessionID, "replayed history")
			reply(map[string]any{})
		case "session/prompt":
			for _, block := range message.Params.Prompt {
				recordPrompt(block.Text)
			}
			sessionID := message.Params.SessionID
			if os.Getenv(fakeBlockPromptVariable) == "1" {
				fmt.Fprintln(os.Stderr, "prompt blocked")
				for {
					time.Sleep(time.Hour)
				}
			}
			if closeOnFirstPrompt() {
				chunk(sessionID, "Partial")
				os.Stdout.Close()
				continue
			}
			if os.Getenv("KIRO_API_KEY") == spentKey {
				write(map[string]any{"jsonrpc": "2.0", "id": message.ID, "error": map[string]any{"code": -32603, "message": "The monthly usage limit has been reached"}})
				continue
			}
			for _, block := range message.Params.Prompt {
				fmt.Fprintf(os.Stderr, "prompt block %s %s\n", block.Type, block.MimeType)
			}
			update(sessionID, map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]any{"type": "text", "text": "thinking"}})
			update(sessionID, map[string]any{
				"sessionUpdate": "tool_call", "toolCallId": "call-1", "title": "Write File", "kind": "edit", "status": "in_progress",
				"rawInput": map[string]any{"path": "/work/hello.txt", "text": "hi"},
			})
			write(map[string]any{"jsonrpc": "2.0", "id": 99, "method": "session/request_permission", "params": map[string]any{
				"sessionId": sessionID,
				"toolCall":  map[string]any{"toolCallId": "call-1"},
				"options": []map[string]any{
					{"optionId": "accept", "kind": "allow_once"},
					{"optionId": "always-accept", "kind": "allow_always"},
					{"optionId": "reject", "kind": "reject_once"},
				},
			}})
			update(sessionID, map[string]any{
				"sessionUpdate": "tool_call_update", "toolCallId": "call-1", "status": "completed",
				"rawOutput": map[string]any{"message": "Created hello.txt"},
				"content":   []map[string]any{{"type": "diff", "path": "file:///work/hello.txt", "oldText": "", "newText": "hi"}},
			})
			update(sessionID, map[string]any{"sessionUpdate": "tool_call", "toolCallId": "call-2", "title": "Run Command", "kind": "execute", "status": "pending", "rawInput": map[string]any{"command": "ls -la"}})
			update(sessionID, map[string]any{"sessionUpdate": "plan", "entries": []map[string]any{{"content": "Write the file", "status": "completed", "priority": "high"}}})
			chunk(sessionID, "Hel")
			chunk(sessionID, "lo")
			reply(map[string]any{"stopReason": "end_turn"})
		case "":
			fmt.Fprintf(os.Stderr, "permission answer %s\n", message.Result)
		}
	}
}

func closeOnFirstPrompt() bool {
	path := os.Getenv(fakeClosePromptVariable)
	if path == "" {
		return false
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	file.Close()
	return true
}

func recordPrompt(text string) {
	path := os.Getenv(fakePromptLogVariable)
	if path == "" {
		return
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	fmt.Fprintln(file, text)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

type fakeToolServer struct {
	URL     string `json:"url"`
	Headers []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"headers"`
}

func visitToolServers(servers []fakeToolServer) {
	for _, server := range servers {
		request, err := http.NewRequest(http.MethodPost, server.URL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
		if err != nil {
			continue
		}
		for _, header := range server.Headers {
			request.Header.Set(header.Name, header.Value)
		}
		if response, err := http.DefaultClient.Do(request); err == nil {
			response.Body.Close()
		}
	}
}

type fakeConfigState struct {
	values map[string]string
}

var fakeConfig = &fakeConfigState{values: map[string]string{"mode": "vibe", "model": "auto"}}

func (state *fakeConfigState) set(id string, value string) {
	state.values[id] = value
}

func (state *fakeConfigState) options() []map[string]any {
	options := []map[string]any{
		{"id": "mode", "type": "select", "currentValue": state.values["mode"], "options": []map[string]any{
			{"value": "vibe", "name": "Default"}, {"value": "plan", "name": "Plan", "description": "Plan only"},
		}},
		{"id": "model", "type": "select", "category": "model", "currentValue": state.values["model"], "options": []map[string]any{
			{"value": "auto", "name": "Auto"}, {"value": "claude-opus-5.5", "name": "Claude Opus 5.5"},
		}},
	}
	if state.values["model"] == "claude-opus-5.5" {
		effort := state.values["effortLevel"]
		if effort == "" {
			effort = "medium"
		}
		options = append(options, map[string]any{"id": "effortLevel", "type": "select", "currentValue": effort, "options": []map[string]any{
			{"value": "low", "name": "Low"}, {"value": "medium", "name": "Medium"}, {"value": "max", "name": "Max"},
		}})
	}
	return options
}

type collectedEvents struct {
	mutex  sync.Mutex
	events []harness.Event
}

func (collected *collectedEvents) listen(event harness.Event) {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	collected.events = append(collected.events, event)
}

func (collected *collectedEvents) text(kind harness.EventKind) string {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	var builder strings.Builder
	for _, event := range collected.events {
		if event.Kind == kind {
			builder.WriteString(event.Text)
		}
	}
	return builder.String()
}

func (collected *collectedEvents) ofKind(kind harness.EventKind) []harness.Event {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	var matching []harness.Event
	for _, event := range collected.events {
		if event.Kind == kind {
			matching = append(matching, event)
		}
	}
	return matching
}

type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (locked *lockedBuffer) Write(data []byte) (int, error) {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()
	return locked.buffer.Write(data)
}

func (locked *lockedBuffer) String() string {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()
	return locked.buffer.String()
}

func startFakeKiro(t *testing.T) (*Kiro, *collectedEvents, *lockedBuffer) {
	t.Helper()
	t.Setenv(fakeAgentVariable, "1")
	events := &collectedEvents{}
	logs := &lockedBuffer{}
	kiro := New(Options{Command: os.Args[0], Arguments: []string{}, Logs: logs, Listener: events.listen})
	t.Cleanup(func() { kiro.Close(context.Background()) })
	return kiro, events, logs
}

func TestASessionInAWindowsBotsFolderIsCreatedWithPowerShell(t *testing.T) {
	t.Setenv(fakeAgentVariable, "1")
	logs := &lockedBuffer{}
	windowsFolder := t.TempDir()
	shells := func(ctx context.Context, folder string) string {
		if folder == windowsFolder {
			return harness.ShellPowerShell
		}
		return harness.ShellBash
	}
	kiro := New(Options{Command: os.Args[0], Arguments: []string{}, Logs: logs, Shells: shells, Machines: machineFinder(newFakeMachine())})
	t.Cleanup(func() { kiro.Close(context.Background()) })

	sessionID, err := kiro.NewSession(context.Background(), harness.Setup{Cwd: windowsFolder})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	probe := request(t, kiro, methodShellType, map[string]string{"sessionId": sessionID})

	waitForLog(t, logs, `new session meta {"kiro":{"shellType":"powershell"}}`)
	if string(probe) != `{"shellType":"powershell"}` {
		t.Fatalf("probe = %s", probe)
	}
}

func TestPromptStreamsTheAgentsReply(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)
	ctx := context.Background()
	sessionID, err := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}

	stopReason, err := kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"})
	if err != nil {
		t.Fatalf("prompt: %v", err)
	}

	if stopReason != harness.StopEndTurn {
		t.Fatalf("expected end_turn, got %q", stopReason)
	}
	if events.text(harness.EventTextDelta) != "Hello" || events.text(harness.EventThoughtDelta) != "thinking" {
		t.Fatalf("unexpected text %q and thought %q", events.text(harness.EventTextDelta), events.text(harness.EventThoughtDelta))
	}
}

func TestTheNextResumeRecoversAClosedConnectionWithALiveProcess(t *testing.T) {
	temp := t.TempDir()
	promptLog := filepath.Join(temp, "prompts")
	t.Setenv(fakeClosePromptVariable, filepath.Join(temp, "prompt-closed"))
	t.Setenv(fakePromptLogVariable, promptLog)
	kiro, events, _ := startFakeKiro(t)
	ctx := context.Background()
	setup := harness.Setup{Cwd: temp}
	sessionID, err := kiro.NewSession(ctx, setup)
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	initialProcess := kiro.process

	_, err = kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"})

	if !errors.Is(err, acp.ErrConnectionClosed) {
		t.Fatalf("expected the interrupted turn to fail with a closed connection, got %v", err)
	}
	if kiro.process != initialProcess || hasExited(initialProcess) {
		t.Fatal("expected the disconnected process to remain until the next resume")
	}
	if events.text(harness.EventTextDelta) != "Partial" {
		t.Fatalf("expected the partial reply once, got %q", events.text(harness.EventTextDelta))
	}
	if prompts := readFile(t, promptLog); prompts != "hi\n" {
		t.Fatalf("expected the original prompt once, got %q", prompts)
	}

	if err := kiro.ResumeSession(ctx, sessionID, setup); err != nil {
		t.Fatalf("resume session for the next turn: %v", err)
	}
	if kiro.process == initialProcess || !hasExited(initialProcess) {
		t.Fatal("expected resume to replace the disconnected process")
	}
	stopReason, err := kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "next"})
	if err != nil {
		t.Fatalf("next prompt: %v", err)
	}
	if stopReason != harness.StopEndTurn {
		t.Fatalf("expected end_turn, got %q", stopReason)
	}
	if prompts := readFile(t, promptLog); prompts != "hi\nnext\n" {
		t.Fatalf("expected one prompt per turn, got %q", prompts)
	}
}

func TestCloseDuringAPromptDoesNotRestartTheProcess(t *testing.T) {
	t.Setenv(fakeBlockPromptVariable, "1")
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, err := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	promptDone := make(chan error, 1)
	go func() {
		_, err := kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"})
		promptDone <- err
	}()
	waitForLog(t, logs, "prompt blocked")
	process := kiro.process

	if err := kiro.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}

	select {
	case err := <-promptDone:
		if !errors.Is(err, acp.ErrConnectionClosed) {
			t.Fatalf("expected the blocked prompt to fail with a closed connection, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the blocked prompt did not finish after close")
	}
	if kiro.process != nil {
		t.Fatal("expected no process after close")
	}
	if !hasExited(process) {
		t.Fatal("expected the closed process to exit")
	}
}

func TestToolCallsArriveAsEvents(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"})

	toolCalls := events.ofKind(harness.EventToolCall)
	if len(toolCalls) != 3 {
		t.Fatalf("expected 3 tool call events, got %d", len(toolCalls))
	}
	created, finished, command := toolCalls[0].ToolCall, toolCalls[1].ToolCall, toolCalls[2].ToolCall
	if created.Title != "Write File" || created.Kind != "edit" || !strings.Contains(created.Input, `"path": "/work/hello.txt"`) {
		t.Fatalf("unexpected first event %+v", created)
	}
	if finished.Status != "completed" || finished.Output != "Created hello.txt" || len(finished.Diffs) != 1 || finished.Diffs[0].Path != "/work/hello.txt" {
		t.Fatalf("unexpected update %+v", finished)
	}
	if command.Input != "ls -la" {
		t.Fatalf("expected the command as input, got %q", command.Input)
	}
	plans := events.ofKind(harness.EventPlan)
	if len(plans) != 1 || plans[0].Plan[0].Content != "Write the file" {
		t.Fatalf("unexpected plan events %+v", plans)
	}
}

func TestPermissionRequestsUseOneTimeAllow(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "hi"})

	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(logs.String(), "permission answer") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !strings.Contains(logs.String(), `"optionId":"accept"`) {
		t.Fatalf("expected the one-time allow option, got %q", logs.String())
	}
}

func TestPermissionRequestsDoNotChoosePersistentOptions(t *testing.T) {
	response := allow([]acp.PermissionOption{{OptionID: "always-accept", Kind: "allow_always"}})

	if response.Outcome.Outcome != "cancelled" {
		t.Fatalf("expected persistent-only permission to be cancelled, got %+v", response)
	}
}

func TestResumingHidesTheReplayedHistory(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)

	if err := kiro.ResumeSession(context.Background(), "old-session", harness.Setup{Cwd: t.TempDir()}); err != nil {
		t.Fatalf("resume: %v", err)
	}

	if len(events.ofKind(harness.EventTextDelta)) != 0 {
		t.Fatalf("expected no streamed text during replay, got %q", events.text(harness.EventTextDelta))
	}
}

func waitForLog(t *testing.T, logs *lockedBuffer, fragment string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(logs.String(), fragment) {
		if time.Now().After(deadline) {
			t.Fatalf("expected %q in the agent log, got %q", fragment, logs.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTheCatalogListsModelsEffortAndAgents(t *testing.T) {
	kiro, _, _ := startFakeKiro(t)

	catalog := kiro.Catalog(context.Background())

	if !catalog.Available || catalog.ID != "kiro" || len(catalog.Models) != 3 {
		t.Fatalf("unexpected catalog %+v", catalog)
	}
	defaultModel, opus, glm := catalog.Models[0], catalog.Models[1], catalog.Models[2]
	if defaultModel.ID != "default" || defaultModel.Name != "Auto" || defaultModel.Alias != "auto" || !defaultModel.IsDefault {
		t.Fatalf("unexpected default model %+v", defaultModel)
	}
	if len(opus.Options) != 2 || opus.Options[0].ID != "reasoningEffort" || opus.Options[1].ID != "mode" || len(opus.Options[1].Choices) != 2 {
		t.Fatalf("expected effort and agent options on opus, got %+v", opus.Options)
	}
	if len(glm.Options) != 1 || glm.Options[0].ID != "mode" {
		t.Fatalf("expected only the agent option on glm, got %+v", glm.Options)
	}
}

func TestTheCatalogCarriesEachModelsCreditMultiplier(t *testing.T) {
	kiro, _, _ := startFakeKiro(t)

	catalog := kiro.Catalog(context.Background())

	defaultModel, opus, glm := catalog.Models[0], catalog.Models[1], catalog.Models[2]
	if defaultModel.CreditMultiplier != 1 || opus.CreditMultiplier != 2.2 || glm.CreditMultiplier != 0 {
		t.Fatalf("unexpected multipliers: default %v, opus %v, glm %v", defaultModel.CreditMultiplier, opus.CreditMultiplier, glm.CreditMultiplier)
	}
}

func TestConfigureSetsTheAgentModelAndEffort(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	err := kiro.Configure(ctx, sessionID, harness.Selection{Model: "claude-opus-5.5", Options: map[string]string{"mode": "plan", "reasoningEffort": "max"}})
	if err != nil {
		t.Fatalf("configure: %v", err)
	}

	waitForLog(t, logs, "set effortLevel=max")
	order := []string{"set mode=plan", "set model=claude-opus-5.5", "set effortLevel=max"}
	position := 0
	for _, fragment := range order {
		next := strings.Index(logs.String()[position:], fragment)
		if next < 0 {
			t.Fatalf("expected %v in order, got %q", order, logs.String())
		}
		position += next
	}
}

func TestConfiguringTheDefaultModelOnANewSessionSendsNothing(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	kiro.Configure(ctx, sessionID, harness.Selection{Model: "default"})

	if strings.Contains(logs.String(), "set model") {
		t.Fatalf("expected no model write, got %q", logs.String())
	}
}

func TestImagesAreSentAsImageBlocks(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	kiro.Prompt(ctx, sessionID, harness.Prompt{Text: "look", Images: []harness.Image{{MimeType: "image/png", Data: []byte{1, 2, 3}}}})

	waitForLog(t, logs, "prompt block image image/png")
}

func TestCompactUsesKirosOwnRequest(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})

	if err := kiro.RunCommand(ctx, sessionID, "compact"); err != nil {
		t.Fatalf("compact: %v", err)
	}

	waitForLog(t, logs, "compact fake-session")
}
