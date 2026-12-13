package harness

import "context"

type EventKind string

const (
	EventTextDelta    EventKind = "text_delta"
	EventThoughtDelta EventKind = "thought_delta"
	EventToolCall     EventKind = "tool_call"
	EventPlan         EventKind = "plan"
)

type StopReason string

const (
	StopEndTurn   StopReason = "end_turn"
	StopCancelled StopReason = "cancelled"
)

type Diff struct {
	Path    string
	OldText string
	NewText string
}

type ToolCall struct {
	ID        string
	Title     string
	Kind      string
	Status    string
	Input     string
	Output    string
	Diffs     []Diff
	Locations []string
}

type PlanEntry struct {
	Content  string
	Status   string
	Priority string
}

type Event struct {
	HarnessSessionID string
	Kind             EventKind
	Text             string
	ToolCall         *ToolCall
	Plan             []PlanEntry
}

type Listener func(Event)

type Harness interface {
	NewSession(ctx context.Context, cwd string) (string, error)
	ResumeSession(ctx context.Context, harnessSessionID string, cwd string) error
	Prompt(ctx context.Context, harnessSessionID string, text string) (StopReason, error)
	Cancel(harnessSessionID string) error
	Close(ctx context.Context) error
}
