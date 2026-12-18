package api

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
	ID     string      `json:"id"`
	TaskID string      `json:"taskId,omitempty"`
	BotID  string      `json:"botId"`
	Title  string      `json:"title"`
	Event  ThreadEvent `json:"event"`
}
