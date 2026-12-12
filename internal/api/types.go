package api

type Session struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Location  string `json:"location"`
	Cwd       string `json:"cwd"`
	Running   bool   `json:"running"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Message struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Role      string `json:"role"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

type SendMessageRequest struct {
	Text string `json:"text"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type EventType string

const (
	EventSessionChanged EventType = "session.changed"
	EventMessageAdded   EventType = "message.added"
	EventMessageDelta   EventType = "message.delta"
	EventTurnFailed     EventType = "turn.failed"
)

type Event struct {
	Type      EventType `json:"type"`
	SessionID string    `json:"sessionId"`
	Session   *Session  `json:"session,omitempty"`
	Message   *Message  `json:"message,omitempty"`
	Text      string    `json:"text,omitempty"`
	Error     string    `json:"error,omitempty"`
}
