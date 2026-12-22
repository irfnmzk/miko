package claude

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

func (record *recorder) text() string {
	parts := []string{}
	for _, event := range record.ofKind(harness.EventTextDelta) {
		parts = append(parts, event.Text)
	}
	return strings.Join(parts, "")
}

func (record *recorder) waitForText(t *testing.T, text string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-record.seen:
			if event.Kind == harness.EventTextDelta && event.Text == text {
				return
			}
		case <-deadline:
			t.Fatalf("no %q from claude", text)
		}
	}
}

type fixture struct {
	claude   *Claude
	events   *recorder
	launches string
}

func newFixture(t *testing.T, scenario string) fixture {
	t.Helper()
	home := t.TempDir()
	launches := filepath.Join(home, "launches.txt")
	events := newRecorder()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("find the test binary: %v", err)
	}
	agent := New(Options{
		Command:     executable,
		Home:        home,
		Environment: []string{fakeScenarioVariable + "=" + scenario, fakeLaunchesVariable + "=" + launches},
		Listener:    events.listen,
	})
	t.Cleanup(func() { agent.Close(context.Background()) })
	return fixture{claude: agent, events: events, launches: launches}
}

func (test fixture) newSession(t *testing.T) string {
	t.Helper()
	id, err := test.claude.NewSession(context.Background(), harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	return id
}

func (test fixture) launchLines(t *testing.T) []string {
	t.Helper()
	data, _ := os.ReadFile(test.launches)
	launches := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var arguments []string
		json.Unmarshal([]byte(line), &arguments)
		launches = append(launches, strings.Join(arguments, " "))
	}
	return launches
}

func TestAPromptStreamsTextToolCallsCostAndContext(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)

	reason, err := test.claude.Prompt(context.Background(), id, harness.Prompt{Text: "list files"})

	if err != nil || reason != harness.StopEndTurn {
		t.Fatalf("prompt ended with %q, %v", reason, err)
	}
	if test.events.text() != "Hello" {
		t.Errorf("text = %q", test.events.text())
	}
	calls := test.events.ofKind(harness.EventToolCall)
	if len(calls) != 2 || calls[0].ToolCall.Title != "ls" || calls[1].ToolCall.Status != statusDone || calls[1].ToolCall.Output != "a.txt" {
		t.Errorf("tool calls = %+v", calls)
	}
	costs := test.events.ofKind(harness.EventTurnCost)
	if len(costs) != 1 || costs[0].Cost != 0.01 {
		t.Errorf("costs = %+v", costs)
	}
	context := test.events.ofKind(harness.EventContextUsage)
	if len(context) == 0 || context[len(context)-1].ContextPercent != 40 {
		t.Errorf("context = %+v", context)
	}
}

func TestEachTurnIsChargedOnlyWhatItAddedToTheProcessTotal(t *testing.T) {
	test := newFixture(t, "answer")
	id := test.newSession(t)

	test.claude.Prompt(context.Background(), id, harness.Prompt{Text: "one"})
	test.claude.Prompt(context.Background(), id, harness.Prompt{Text: "two"})

	costs := test.events.ofKind(harness.EventTurnCost)
	if len(costs) != 2 || costs[0].Cost != 0.01 || costs[1].Cost < 0.0099 || costs[1].Cost > 0.0101 {
		t.Fatalf("costs = %+v", costs)
	}
	if launches := test.launchLines(t); len(launches) != 1 {
		t.Fatalf("expected one claude process for both turns, got %d", len(launches))
	}
}

func TestANewSessionStartsWithItsIDAndAResumedOneResumes(t *testing.T) {
	test := newFixture(t, "answer")
	fresh := test.newSession(t)
	test.claude.Prompt(context.Background(), fresh, harness.Prompt{Text: "hi"})
	test.claude.ResumeSession(context.Background(), "5b6da171-4938-4979-8233-6fa636300ec3", harness.Setup{Cwd: "/home/miko/bots/b1/home", Owner: "b1"})
	test.claude.Prompt(context.Background(), "5b6da171-4938-4979-8233-6fa636300ec3", harness.Prompt{Text: "hi again"})

	launches := test.launchLines(t)
	if len(launches) != 2 || !strings.Contains(launches[0], "--session-id "+fresh) || !strings.Contains(launches[1], "--resume 5b6da171") {
		t.Fatalf("launches = %q", launches)
	}
}

func TestAResumeOfASessionClaudeNeverSavedStartsItFresh(t *testing.T) {
	test := newFixture(t, "missing-session")
	test.claude.ResumeSession(context.Background(), "5b6da171-4938-4979-8233-6fa636300ec3", harness.Setup{Owner: "b1"})

	reason, err := test.claude.Prompt(context.Background(), "5b6da171-4938-4979-8233-6fa636300ec3", harness.Prompt{Text: "hi"})

	if err != nil || reason != harness.StopEndTurn {
		t.Fatalf("prompt ended with %q, %v", reason, err)
	}
	launches := test.launchLines(t)
	if len(launches) != 2 || !strings.Contains(launches[1], "--session-id 5b6da171") {
		t.Fatalf("launches = %q", launches)
	}
}

func TestASteerThatClaudeRunsAfterTheTurnKeepsTheTurnOpenUntilItIsAnswered(t *testing.T) {
	test := newFixture(t, "steer")
	id := test.newSession(t)
	finished := make(chan harness.StopReason, 1)
	go func() {
		reason, _ := test.claude.Prompt(context.Background(), id, harness.Prompt{Text: "start"})
		finished <- reason
	}()
	test.events.waitForText(t, "working")

	if err := test.claude.Steer(context.Background(), id, "also this"); err != nil {
		t.Fatalf("steer: %v", err)
	}

	select {
	case reason := <-finished:
		if reason != harness.StopEndTurn || test.events.text() != "workingand the steer" {
			t.Fatalf("turn ended with %q and text %q", reason, test.events.text())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the turn never ended")
	}
	if untaken := test.claude.TakeBackSteers(context.Background(), id); len(untaken) != 0 {
		t.Fatalf("expected claude to have taken every steer, got %q", untaken)
	}
}

func TestStopInterruptsTheTurnAndFailsTheRunningTool(t *testing.T) {
	test := newFixture(t, "stop")
	id := test.newSession(t)
	finished := make(chan harness.StopReason, 1)
	go func() {
		reason, _ := test.claude.Prompt(context.Background(), id, harness.Prompt{Text: "sleep"})
		finished <- reason
	}()
	deadline := time.After(5 * time.Second)
	for len(test.events.ofKind(harness.EventToolCall)) == 0 {
		select {
		case <-test.events.seen:
		case <-deadline:
			t.Fatal("the tool never started")
		}
	}

	test.claude.Cancel(id)

	select {
	case reason := <-finished:
		if reason != harness.StopCancelled {
			t.Fatalf("turn ended with %q", reason)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("stop did not end the turn")
	}
	calls := test.events.ofKind(harness.EventToolCall)
	if last := calls[len(calls)-1].ToolCall; last.Status != statusFailed {
		t.Fatalf("expected the running tool to fail, got %+v", last)
	}
}

func TestTheCatalogListsClaudeCodesModelsWithEffortAndOnlyCompact(t *testing.T) {
	test := newFixture(t, "catalog")

	catalog := test.claude.Catalog(context.Background())

	if !catalog.Available || len(catalog.Models) != 2 {
		t.Fatalf("catalog = %+v", catalog)
	}
	opus := catalog.Models[0]
	if opus.ID != "opus" || !opus.IsDefault || len(opus.Options) != 1 || len(opus.Options[0].Choices) != 5 {
		t.Errorf("opus = %+v", opus)
	}
	if catalog.Models[1].Options != nil {
		t.Errorf("haiku has no effort levels, got %+v", catalog.Models[1].Options)
	}
	if len(catalog.SlashCommands) != 1 || catalog.SlashCommands[0].Name != "compact" {
		t.Errorf("commands = %+v", catalog.SlashCommands)
	}
}
