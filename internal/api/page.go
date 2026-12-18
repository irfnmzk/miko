package api

type BotPage struct {
	File      string `json:"file"`
	Title     string `json:"title"`
	SessionID string `json:"sessionId"`
	TaskID    string `json:"taskId"`
	TaskTitle string `json:"taskTitle"`
	ShownAt   string `json:"shownAt"`
}
