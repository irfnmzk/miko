package api

type ThreadState string

const (
	ThreadOpen     ThreadState = "open"
	ThreadReady    ThreadState = "ready"
	ThreadFinished ThreadState = "finished"
	ThreadCleaned  ThreadState = "cleaned"
)

const EventThreadsChanged EventType = "threads.changed"

type Thread struct {
	ID         string      `json:"id"`
	BotID      string      `json:"botId"`
	SessionID  string      `json:"sessionId"`
	Title      string      `json:"title"`
	State      ThreadState `json:"state"`
	Running    bool        `json:"running"`
	Summary    string      `json:"summary"`
	StartedBy  string      `json:"startedBy"`
	CreatedAt  string      `json:"createdAt"`
	ReadyAt    string      `json:"readyAt"`
	FinishedAt string      `json:"finishedAt"`
}

type ThreadEvent string

const (
	ThreadEventRequest  ThreadEvent = "request"
	ThreadEventStarted  ThreadEvent = "started"
	ThreadEventReady    ThreadEvent = "ready"
	ThreadEventFinished ThreadEvent = "finished"
	ThreadEventClosed   ThreadEvent = "closed"
	ThreadEventNote     ThreadEvent = "note"
)

type ThreadMention struct {
	ID    string      `json:"id"`
	BotID string      `json:"botId"`
	Title string      `json:"title"`
	Event ThreadEvent `json:"event"`
}

type ThreadSettings struct {
	AskFirst       bool `json:"askFirst"`
	MaxOpen        int  `json:"maxOpen"`
	CloseReadyDays int  `json:"closeReadyDays"`
}
