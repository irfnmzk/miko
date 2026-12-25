package harness

import (
	"context"
	"errors"
)

type EventKind string

const (
	EventTextDelta    EventKind = "text_delta"
	EventThoughtDelta EventKind = "thought_delta"
	EventToolCall     EventKind = "tool_call"
	EventPlan         EventKind = "plan"
	EventCompacted    EventKind = "compacted"
	EventContextUsage EventKind = "context_usage"
	EventTurnCost     EventKind = "turn_cost"
	EventNotice       EventKind = "notice"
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
	ContextPercent   float64
	Cost             float64
}

type Listener func(Event)

type Choice struct {
	ID          string
	Label       string
	Description string
	IsDefault   bool
}

type Option struct {
	ID      string
	Label   string
	Choices []Choice
}

type Model struct {
	ID               string
	Name             string
	Alias            string
	IsDefault        bool
	CreditMultiplier float64
	Logo             string
	Images           bool
	Options          []Option
}

type SlashCommand struct {
	Name        string
	Description string
}

type Catalog struct {
	ID            string
	Name          string
	Models        []Model
	SlashCommands []SlashCommand
	Available     bool
	Problem       string
}

type Selection struct {
	Model   string
	Options map[string]string
}

type Image struct {
	MimeType string
	Data     []byte
}

type Prompt struct {
	Text   string
	Images []Image
}

type Header struct {
	Name  string
	Value string
}

type ToolServer struct {
	Name    string
	URL     string
	Headers []Header
}

type Setup struct {
	Cwd         string
	ToolServers []ToolServer
	Owner       string
}

type Credential struct {
	AccountID string
	Key       string
}

type Harness interface {
	ID() string
	CostUnit() string
	Catalog(ctx context.Context) Catalog
	NewSession(ctx context.Context, setup Setup) (string, error)
	ResumeSession(ctx context.Context, harnessSessionID string, setup Setup) error
	Configure(ctx context.Context, harnessSessionID string, selection Selection) error
	Prompt(ctx context.Context, harnessSessionID string, prompt Prompt) (StopReason, error)
	CanSteer() bool
	Steer(ctx context.Context, harnessSessionID string, text string) error
	TakeBackSteers(ctx context.Context, harnessSessionID string) []string
	RunCommand(ctx context.Context, harnessSessionID string, command string) error
	Cancel(harnessSessionID string) error
	Close(ctx context.Context) error
}

type Sleeper interface {
	IsAsleep(harnessSessionID string) bool
}

const (
	UnitCredits = "credits"
	UnitDollars = "usd"
	UnitTokens  = "tokens"
)

var ErrOutOfCredits = errors.New("this account is out of credits")
