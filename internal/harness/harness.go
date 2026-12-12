package harness

import "context"

type EventKind string

const EventTextDelta EventKind = "text_delta"

type Event struct {
	HarnessSessionID string
	Kind             EventKind
	Text             string
}

type Listener func(Event)

type Harness interface {
	NewSession(ctx context.Context, cwd string) (string, error)
	ResumeSession(ctx context.Context, harnessSessionID string, cwd string) error
	Prompt(ctx context.Context, harnessSessionID string, text string) error
	Cancel(harnessSessionID string) error
	Close(ctx context.Context) error
}
