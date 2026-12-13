package api

type Session struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Location   string `json:"location"`
	Cwd        string `json:"cwd"`
	ProjectID  string `json:"projectId"`
	Branch     string `json:"branch"`
	BaseBranch string `json:"baseBranch"`
	Running    bool   `json:"running"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type Message struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Role      string `json:"role"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

type CreateSessionRequest struct {
	ProjectID  string `json:"projectId"`
	Location   string `json:"location"`
	Branch     string `json:"branch"`
	BaseBranch string `json:"baseBranch"`
}

type Project struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	IsRepository  bool   `json:"isRepository"`
	HasCommits    bool   `json:"hasCommits"`
	CurrentBranch string `json:"currentBranch"`
	SessionCount  int    `json:"sessionCount"`
	CreatedAt     string `json:"createdAt"`
}

type AddProjectRequest struct {
	Path string `json:"path"`
}

type Folder struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	IsRepository bool   `json:"isRepository"`
}

type FolderListing struct {
	Path    string   `json:"path"`
	Parent  string   `json:"parent"`
	Folders []Folder `json:"folders"`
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
	EventProjectChanged EventType = "project.changed"
	EventProjectRemoved EventType = "project.removed"
)

type Event struct {
	Type      EventType `json:"type"`
	SessionID string    `json:"sessionId,omitempty"`
	ProjectID string    `json:"projectId,omitempty"`
	Project   *Project  `json:"project,omitempty"`
	Session   *Session  `json:"session,omitempty"`
	Message   *Message  `json:"message,omitempty"`
	Text      string    `json:"text,omitempty"`
	Error     string    `json:"error,omitempty"`
}
