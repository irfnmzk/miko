package api

type TaskState string

const (
	TaskTodo     TaskState = "todo"
	TaskWorking  TaskState = "working"
	TaskNeedsYou TaskState = "needs_you"
	TaskReview   TaskState = "review"
	TaskBlocked  TaskState = "blocked"
	TaskDone     TaskState = "done"
	TaskDropped  TaskState = "dropped"
)

const (
	EventTasksChanged      EventType = "tasks.changed"
	EventGroupTasksChanged EventType = "group.tasks.changed"
)

type NewGroupTaskRequest struct {
	Title string `json:"title"`
	Notes string `json:"notes"`
}

type GiveTaskRequest struct {
	BotID string `json:"botId"`
}

type Task struct {
	ID        string      `json:"id"`
	BotID     string      `json:"botId"`
	GroupID   string      `json:"groupId"`
	GroupName string      `json:"groupName"`
	Title     string      `json:"title"`
	Notes     string      `json:"notes"`
	Summary   string      `json:"summary"`
	Branch    string      `json:"branch"`
	State     TaskState   `json:"state"`
	Thread    *TaskThread `json:"thread,omitempty"`
	CreatedAt string      `json:"createdAt"`
	UpdatedAt string      `json:"updatedAt"`
}

type TaskThread struct {
	ID        string         `json:"id"`
	SessionID string         `json:"sessionId"`
	Summary   string         `json:"summary"`
	LastReply string         `json:"lastReply"`
	StartedBy string         `json:"startedBy"`
	Cleaned   bool           `json:"cleaned"`
	Worktrees []TaskWorktree `json:"worktrees"`
}

type TaskWorktree struct {
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
	Base   string `json:"base"`
}
