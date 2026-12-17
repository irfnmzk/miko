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
	ID    string      `json:"id"`
	BotID string      `json:"botId"`
	Title string      `json:"title"`
	Event ThreadEvent `json:"event"`
}

type ThreadSettings struct {
	CloseWaitingDays int `json:"closeWaitingDays"`
}
