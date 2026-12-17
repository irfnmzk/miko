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

const EventTasksChanged EventType = "tasks.changed"

type Task struct {
	ID        string      `json:"id"`
	BotID     string      `json:"botId"`
	Title     string      `json:"title"`
	Notes     string      `json:"notes"`
	State     TaskState   `json:"state"`
	Thread    *TaskThread `json:"thread,omitempty"`
	CreatedAt string      `json:"createdAt"`
	UpdatedAt string      `json:"updatedAt"`
}

type TaskThread struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Summary   string `json:"summary"`
	StartedBy string `json:"startedBy"`
	Cleaned   bool   `json:"cleaned"`
}
