package antigravity

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

type recorder struct {
	mutex  sync.Mutex
	events []harness.Event
	seen   chan harness.Event
}

func newRecorder() *recorder {
	return &recorder{seen: make(chan harness.Event, 256)}
}

func (record *recorder) listen(event harness.Event) {
	record.mutex.Lock()
	record.events = append(record.events, event)
	record.mutex.Unlock()
	record.seen <- event
}

func (record *recorder) ofKind(kind harness.EventKind) []harness.Event {
	record.mutex.Lock()
	defer record.mutex.Unlock()
	found := []harness.Event{}
	for _, event := range record.events {
		if event.Kind == kind {
			found = append(found, event)
		}
	}
	return found
}

func (record *recorder) text(kind harness.EventKind) string {
	parts := []string{}
	for _, event := range record.ofKind(kind) {
		parts = append(parts, event.Text)
	}
	return strings.Join(parts, "")
}

func (record *recorder) waitFor(t *testing.T, matches func(harness.Event) bool) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-record.seen:
			if matches(event) {
				return
			}
		case <-deadline:
			t.Fatal("antigravity never sent the awaited event")
		}
	}
}

type fixture struct {
	antigravity *Antigravity
	events      *recorder
	home        string
	records     string
}

func newFixture(t *testing.T, scenario string) fixture {
	t.Helper()
	return startFixture(t, scenario, t.TempDir())
}

func startFixture(t *testing.T, scenario string, home string) fixture {
	t.Helper()
	records := filepath.Join(home, "records.jsonl")
	events := newRecorder()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("find the test binary: %v", err)
	}
	agent := New(Options{
		Command:     executable,
		Home:        home,
		Environment: []string{fakeScenarioVariable + "=" + scenario, fakeRecordVariable + "=" + records},
		Listener:    events.listen,
		ToolServer: func(session machinetools.Session) harness.ToolServer {
			return harness.ToolServer{Name: machinetools.ServerName, URL: "http://127.0.0.1:7420/mcp", Headers: []harness.Header{{Name: "Authorization", Value: "Bearer secret"}}}
		},
	})
	t.Cleanup(func() { agent.Close(context.Background()) })
	return fixture{antigravity: agent, events: events, home: home, records: records}
}

func (test fixture) newSession(t *testing.T) string {
	t.Helper()
	id, err := test.antigravity.NewSession(context.Background(), harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	return id
}

type recorded struct {
	Launch     []string        `json:"launch"`
	GeminiHome string          `json:"geminiHome"`
	APIKey     string          `json:"apiKey"`
	Method     string          `json:"method"`
	Params     json.RawMessage `json:"params"`
}

func (test fixture) recorded(t *testing.T) []recorded {
	t.Helper()
	data, _ := os.ReadFile(test.records)
	lines := []recorded{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var entry recorded
		if json.Unmarshal([]byte(line), &entry) == nil {
			lines = append(lines, entry)
		}
	}
	return lines
}

func (test fixture) callsTo(t *testing.T, method string) []json.RawMessage {
	t.Helper()
	calls := []json.RawMessage{}
	for _, entry := range test.recorded(t) {
		if entry.Method == method {
			calls = append(calls, entry.Params)
		}
	}
	return calls
}

func TestAPromptStreamsTextThoughtsToolCallsPlansTokensAndContext(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)

	reason, err := test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "list files"})

	if err != nil || reason != harness.StopEndTurn {
		t.Fatalf("prompt ended with %q, %v", reason, err)
	}
	if test.events.text(harness.EventTextDelta) != "Hello" || test.events.text(harness.EventThoughtDelta) != "thinking" {
		t.Errorf("text = %q", test.events.text(harness.EventTextDelta))
	}
	calls := test.events.ofKind(harness.EventToolCall)
	if len(calls) != 2 || calls[0].ToolCall.Title != "ls" || strings.Contains(calls[0].ToolCall.Input, "toolSummary") || calls[1].ToolCall.Status != statusDone || calls[1].ToolCall.Output != "a.txt" {
		t.Errorf("tool calls = %+v", calls)
	}
	plans := test.events.ofKind(harness.EventPlan)
	if len(plans) != 1 || len(plans[0].Plan) != 2 || plans[0].Plan[0].Status != statusDone || plans[0].Plan[1].Content != "Report" {
		t.Errorf("plans = %+v", plans)
	}
	costs := test.events.ofKind(harness.EventTurnCost)
	if len(costs) != 1 || costs[0].Cost != 500 {
		t.Errorf("costs = %+v", costs)
	}
	usage := test.events.ofKind(harness.EventContextUsage)
	if len(usage) == 0 || usage[len(usage)-1].ContextPercent != 40 {
		t.Errorf("context = %+v", usage)
	}
}

func TestAntigravityRunsAsMikosAgentWithItsOwnFolderAndNoAPIKey(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "leaked")
	test := newFixture(t, "answer")
	id := test.newSession(t)

	test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	launch := test.recorded(t)[0]
	if !strings.Contains(strings.Join(launch.Launch, " "), "--agent miko") || launch.GeminiHome != filepath.Join(test.home, geminiFolder) || launch.APIKey != "" {
		t.Errorf("launch = %+v", launch)
	}
	agent, err := os.ReadFile(filepath.Join(test.home, geminiFolder, "config", "agents", agentFileName))
	if err != nil || !strings.Contains(string(agent), "excludeDefaultComponents: true") || !strings.Contains(string(agent), "inheritCustomizations: false") {
		t.Errorf("agent file = %q, %v", agent, err)
	}
}

func TestBotSessionsGetMikosToolsLoadedUpFrontWithTheComputerPrompt(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)

	test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	var params acp.NewSessionParams
	json.Unmarshal(test.callsTo(t, "session/new")[0], &params)
	if len(params.MCPServers) != 1 || params.MCPServers[0].Name != machinetools.ServerName || params.MCPServers[0].Headers[0].Value != "Bearer secret" {
		t.Errorf("servers = %+v", params.MCPServers)
	}
	meta, _ := json.Marshal(params.Meta)
	if !strings.Contains(string(meta), `"eagerMcpServers":["computer"]`) || !strings.Contains(string(meta), "/home/miko/bots/b1/home") {
		t.Errorf("meta = %s", meta)
	}
}

func TestTheChosenModelAndThinkingAreSetBeforeThePrompt(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)
	test.antigravity.Configure(context.Background(), id, harness.Selection{Model: "gemini-4-hydrogen", Options: map[string]string{effortConfigID: "high"}})

	test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	sets := test.callsTo(t, acp.MethodSetConfigOption)
	if len(sets) != 1 || !strings.Contains(string(sets[0]), `"value":"gemini-4-hydrogen"`) {
		t.Errorf("config changes = %s", sets)
	}
}

func TestATurnContinuesTheSavedSessionAfterMikoRestarts(t *testing.T) {
	first := newFixture(t, "answer")
	id := first.newSession(t)
	first.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})
	first.antigravity.Close(context.Background())

	second := startFixture(t, "answer", first.home)
	second.antigravity.ResumeSession(context.Background(), id, harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	second.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "again"})

	resumes := second.callsTo(t, acp.MethodSessionResume)
	if len(resumes) != 1 || !strings.Contains(string(resumes[0]), `"sessionId":"agy-1"`) {
		t.Errorf("resumes = %s", resumes)
	}
}

func TestASessionAntigravityLostStartsFresh(t *testing.T) {
	first := newFixture(t, "answer")
	id := first.newSession(t)
	first.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})
	first.antigravity.Close(context.Background())

	second := startFixture(t, "lost-session", first.home)
	second.antigravity.ResumeSession(context.Background(), id, harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	second.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "again"})

	if len(second.callsTo(t, acp.MethodSessionNew)) != 2 {
		t.Errorf("antigravity did not start a new session after losing the old one")
	}
}

func TestATurnStaysOpenUntilTheSteerIsAnswered(t *testing.T) {
	test := newFixture(t, "steer")
	id := test.newSession(t)
	done := make(chan error, 1)
	go func() {
		_, err := test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "work"})
		done <- err
	}()
	test.events.waitFor(t, func(event harness.Event) bool { return event.Text == "working" })

	if err := test.antigravity.Steer(context.Background(), id, "also this"); err != nil {
		t.Fatalf("steer: %v", err)
	}

	if err := <-done; err != nil {
		t.Fatalf("prompt: %v", err)
	}
	if test.events.text(harness.EventTextDelta) != "working and the steer" {
		t.Errorf("text = %q", test.events.text(harness.EventTextDelta))
	}
	costs := test.events.ofKind(harness.EventTurnCost)
	if len(costs) != 1 || costs[0].Cost != 150 {
		t.Errorf("costs = %+v", costs)
	}
}

func TestStopCancelsTheTurnAndFailsTheRunningTool(t *testing.T) {
	test := newFixture(t, "stop")
	id := test.newSession(t)
	done := make(chan harness.StopReason, 1)
	go func() {
		reason, _ := test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "sleep"})
		done <- reason
	}()
	test.events.waitFor(t, func(event harness.Event) bool { return event.Kind == harness.EventToolCall })

	test.antigravity.Cancel(id)

	if reason := <-done; reason != harness.StopCancelled {
		t.Errorf("reason = %q", reason)
	}
	calls := test.events.ofKind(harness.EventToolCall)
	if calls[len(calls)-1].ToolCall.Status != statusFailed {
		t.Errorf("last tool call = %+v", calls[len(calls)-1].ToolCall)
	}
}

func TestTheCatalogGroupsModelsWithTheirThinkingLevels(t *testing.T) {
	test := newFixture(t, "answer")

	catalog := test.antigravity.Catalog(context.Background())

	if !catalog.Available || len(catalog.Models) != 2 {
		t.Fatalf("catalog = %+v", catalog)
	}
	helium := catalog.Models[0]
	if helium.ID != "gemini-helium" || helium.Name != "Gemini Helium" || !helium.IsDefault {
		t.Errorf("model = %+v", helium)
	}
	choices := helium.Options[0].Choices
	if len(choices) != 2 || choices[0].ID != "low" || !choices[1].IsDefault {
		t.Errorf("choices = %+v", choices)
	}
	if len(catalog.SlashCommands) != 0 {
		t.Errorf("commands = %+v", catalog.SlashCommands)
	}
}

func TestASignedOutAntigravityAsksForSignIn(t *testing.T) {
	test := newFixture(t, "signed-out")

	catalog := test.antigravity.Catalog(context.Background())

	if catalog.Available || !strings.Contains(catalog.Problem, "agy login") {
		t.Errorf("catalog = %+v", catalog)
	}
}

func TestTheStatusShowsTheAccountTierAndWeeklyLimit(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)
	test.antigravity.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	status := test.antigravity.Status(context.Background())

	if status.Readiness.Account != "rina@example.com" || status.Plan != "Antigravity Starter Quota" {
		t.Errorf("status = %+v", status)
	}
	if len(status.Limits) != 1 || status.Limits[0].Kind != "seven_day" || status.Limits[0].UsedPercent != 25 || status.Limits[0].Name != "Gemini Models" {
		t.Errorf("limits = %+v", status.Limits)
	}
}

func TestPermissionRequestsAreAllowed(t *testing.T) {
	answer := allow([]acp.PermissionOption{{OptionID: "once", Kind: "allow_once"}, {OptionID: "always", Kind: "allow_always"}, {OptionID: "no", Kind: "reject_once"}})

	if answer.Outcome.OptionID != "always" {
		t.Errorf("answer = %+v", answer)
	}
}
