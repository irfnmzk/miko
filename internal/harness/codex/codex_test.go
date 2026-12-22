package codex

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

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
			t.Fatal("codex never sent the awaited event")
		}
	}
}

type fixture struct {
	codex   *Codex
	events  *recorder
	home    string
	records string
}

func newFixture(t *testing.T, scenario string) fixture {
	t.Helper()
	home := t.TempDir()
	return startFixture(t, scenario, home)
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
	return fixture{codex: agent, events: events, home: home, records: records}
}

func (test fixture) newSession(t *testing.T) string {
	t.Helper()
	id, err := test.codex.NewSession(context.Background(), harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	return id
}

type recorded struct {
	Launch []string        `json:"launch"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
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

	reason, err := test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "list files"})

	if err != nil || reason != harness.StopEndTurn {
		t.Fatalf("prompt ended with %q, %v", reason, err)
	}
	if test.events.text(harness.EventTextDelta) != "Hello" || test.events.text(harness.EventThoughtDelta) != "thinking" {
		t.Errorf("text = %q, thoughts = %q", test.events.text(harness.EventTextDelta), test.events.text(harness.EventThoughtDelta))
	}
	calls := test.events.ofKind(harness.EventToolCall)
	if len(calls) != 2 || calls[0].ToolCall.Title != "ls" || calls[1].ToolCall.Status != statusDone || calls[1].ToolCall.Output != "a.txt" {
		t.Errorf("tool calls = %+v", calls)
	}
	plans := test.events.ofKind(harness.EventPlan)
	if len(plans) != 1 || plans[0].Plan[0].Content != "List files" || plans[0].Plan[0].Status != "in_progress" {
		t.Errorf("plans = %+v", plans)
	}
	costs := test.events.ofKind(harness.EventTurnCost)
	if len(costs) != 1 || costs[0].Cost != 700 {
		t.Errorf("costs = %+v", costs)
	}
	usage := test.events.ofKind(harness.EventContextUsage)
	if len(usage) == 0 || usage[len(usage)-1].ContextPercent != 40 {
		t.Errorf("context = %+v", usage)
	}
}

func TestBotThreadsGetMikosToolsAndNoneOfTheUsersServers(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)

	test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	starts := test.callsTo(t, methodThreadStart)
	if len(starts) != 1 {
		t.Fatalf("thread starts = %d", len(starts))
	}
	var params threadParams
	json.Unmarshal(starts[0], &params)
	if params.Config["mcp_servers.usersrv.enabled"] != false || params.Config["mcp_servers.computer.url"] != "http://127.0.0.1:7420/mcp" || params.Config["mcp_servers.computer.default_tools_approval_mode"] != approveAll {
		t.Errorf("config = %+v", params.Config)
	}
	if params.ApprovalPolicy != approvalNever || params.Sandbox != sandboxReadOnly || !strings.Contains(params.DeveloperInstructions, "/home/miko/bots/b1/home") {
		t.Errorf("thread = %+v", params)
	}
	for _, entry := range test.recorded(t) {
		if len(entry.Launch) > 0 && strings.Contains(strings.Join(entry.Launch, " "), "secret") {
			t.Errorf("the tool token is on the command line: %v", entry.Launch)
		}
	}
}

func TestATurnContinuesTheSavedThreadAfterMikoRestarts(t *testing.T) {
	first := newFixture(t, "answer")
	id := first.newSession(t)
	first.codex.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})
	first.codex.Close(context.Background())

	second := startFixture(t, "answer", first.home)
	second.codex.ResumeSession(context.Background(), id, harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	reason, err := second.codex.Prompt(context.Background(), id, harness.Prompt{Text: "again"})

	if err != nil || reason != harness.StopEndTurn {
		t.Fatalf("prompt ended with %q, %v", reason, err)
	}
	resumes := second.callsTo(t, methodThreadResume)
	if len(resumes) != 1 || !strings.Contains(string(resumes[0]), `"threadId":"thread-1"`) {
		t.Errorf("resumes = %s", resumes)
	}
}

func TestAThreadCodexLostStartsFresh(t *testing.T) {
	first := newFixture(t, "answer")
	id := first.newSession(t)
	first.codex.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})
	first.codex.Close(context.Background())

	second := startFixture(t, "lost-thread", first.home)
	second.codex.ResumeSession(context.Background(), id, harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	second.codex.Prompt(context.Background(), id, harness.Prompt{Text: "again"})

	if len(second.callsTo(t, methodThreadStart)) != 2 {
		t.Errorf("codex did not start a new thread after losing the old one")
	}
}

func TestASteerCodexTakesIsNotHandedBack(t *testing.T) {
	test := newFixture(t, "steer")
	id := test.newSession(t)
	done := make(chan error, 1)
	go func() {
		_, err := test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "work"})
		done <- err
	}()
	test.events.waitFor(t, func(event harness.Event) bool { return event.Text == "working" })

	if err := test.codex.Steer(context.Background(), id, "also this"); err != nil {
		t.Fatalf("steer: %v", err)
	}

	if err := <-done; err != nil {
		t.Fatalf("prompt: %v", err)
	}
	if untaken := test.codex.TakeBackSteers(context.Background(), id); len(untaken) != 0 {
		t.Errorf("untaken = %v", untaken)
	}
	if test.events.text(harness.EventTextDelta) != "working and the steer" {
		t.Errorf("text = %q", test.events.text(harness.EventTextDelta))
	}
}

func TestASteerCodexNeverRecordedIsHandedBack(t *testing.T) {
	test := newFixture(t, "lost-steer")
	id := test.newSession(t)
	done := make(chan error, 1)
	go func() {
		_, err := test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "work"})
		done <- err
	}()
	test.events.waitFor(t, func(event harness.Event) bool { return event.Text == "working" })
	test.codex.Steer(context.Background(), id, "also this")
	<-done

	untaken := test.codex.TakeBackSteers(context.Background(), id)

	if len(untaken) != 1 || untaken[0] != "also this" {
		t.Errorf("untaken = %v", untaken)
	}
}

func TestStopInterruptsTheTurnAndFailsTheRunningTool(t *testing.T) {
	test := newFixture(t, "stop")
	id := test.newSession(t)
	done := make(chan harness.StopReason, 1)
	go func() {
		reason, _ := test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "sleep"})
		done <- reason
	}()
	test.events.waitFor(t, func(event harness.Event) bool { return event.Kind == harness.EventToolCall })

	test.codex.Cancel(id)

	if reason := <-done; reason != harness.StopCancelled {
		t.Errorf("reason = %q", reason)
	}
	calls := test.events.ofKind(harness.EventToolCall)
	if calls[len(calls)-1].ToolCall.Status != statusFailed {
		t.Errorf("last tool call = %+v", calls[len(calls)-1].ToolCall)
	}
}

func TestAFailedTurnReportsCodexsOwnMessage(t *testing.T) {
	test := newFixture(t, "fail")
	id := test.newSession(t)

	_, err := test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	if err == nil || !strings.Contains(err.Error(), "not supported when using Codex with a ChatGPT account") {
		t.Errorf("err = %v", err)
	}
}

func TestCompactCompactsTheThread(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)
	test.codex.Prompt(context.Background(), id, harness.Prompt{Text: "hi"})

	if err := test.codex.RunCommand(context.Background(), id, compactCommand); err != nil {
		t.Fatalf("compact: %v", err)
	}

	if len(test.events.ofKind(harness.EventCompacted)) != 1 {
		t.Errorf("no compacted event")
	}
}

func TestTheCatalogListsVisibleModelsWithTheirEffortLevels(t *testing.T) {
	test := newFixture(t, "answer")

	catalog := test.codex.Catalog(context.Background())

	if !catalog.Available || len(catalog.Models) != 1 {
		t.Fatalf("catalog = %+v", catalog)
	}
	model := catalog.Models[0]
	if model.ID != "gpt-6-luna" || !model.IsDefault || !model.Images || len(model.Options) != 1 {
		t.Errorf("model = %+v", model)
	}
	choices := model.Options[0].Choices
	if len(choices) != 3 || choices[2].Label != "Extra high" || !choices[1].IsDefault {
		t.Errorf("choices = %+v", choices)
	}
	if len(catalog.SlashCommands) != 1 || catalog.SlashCommands[0].Name != compactCommand {
		t.Errorf("commands = %+v", catalog.SlashCommands)
	}
}

func TestACodexThatGivesTheModelItsOwnToolsIsRefused(t *testing.T) {
	test := newFixture(t, "own-tools")

	catalog := test.codex.Catalog(context.Background())

	if catalog.Available || !strings.Contains(catalog.Problem, "exec_command") {
		t.Errorf("catalog = %+v", catalog)
	}
}

func TestTheStatusShowsTheAccountPlanAndLimits(t *testing.T) {
	test := newFixture(t, "answer")

	status := test.codex.Status(context.Background())

	if !status.Readiness.SignedIn || status.Readiness.Account != "rina@example.com" || status.Plan != "plus" {
		t.Errorf("status = %+v", status)
	}
	kinds := map[string]float64{}
	for _, window := range status.Limits {
		kinds[window.Kind] = window.UsedPercent
	}
	if kinds["five_hour"] != 12 || kinds["seven_day"] != 40 {
		t.Errorf("limits = %+v", status.Limits)
	}
}
