package api

type Session struct {
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	Location     string            `json:"location"`
	Cwd          string            `json:"cwd"`
	ProjectID    string            `json:"projectId"`
	Branch       string            `json:"branch"`
	BaseBranch   string            `json:"baseBranch"`
	Harness      string            `json:"harness"`
	Model        string            `json:"model"`
	ModelOptions map[string]string `json:"modelOptions"`
	Running      bool              `json:"running"`
	CreatedAt    string            `json:"createdAt"`
	UpdatedAt    string            `json:"updatedAt"`
}

type ItemKind string

const (
	ItemMessage  ItemKind = "message"
	ItemThought  ItemKind = "thought"
	ItemToolCall ItemKind = "tool_call"
	ItemPlan     ItemKind = "plan"
	ItemNotice   ItemKind = "notice"
	ItemError    ItemKind = "error"
	ItemTakeover ItemKind = "takeover"
	ItemOrigin   ItemKind = "origin"
	ItemHandoff  ItemKind = "handoff"
	ItemApproval ItemKind = "approval"
	ItemQuestion ItemKind = "question"
)

type Item struct {
	ID          string       `json:"id"`
	SessionID   string       `json:"sessionId"`
	Kind        ItemKind     `json:"kind"`
	Role        string       `json:"role"`
	Text        string       `json:"text"`
	ToolCall    *ToolCall    `json:"toolCall,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	Plan        []PlanEntry  `json:"plan,omitempty"`
	Takeover    *Takeover    `json:"takeover,omitempty"`
	Routine     string       `json:"routine,omitempty"`
	BotID       string       `json:"botId,omitempty"`
	Files       []string     `json:"files,omitempty"`
	Origin      *TurnOrigin  `json:"origin,omitempty"`
	Handoff     *Handoff     `json:"handoff,omitempty"`
	Card        *Card        `json:"card,omitempty"`
	CreatedAt   string       `json:"createdAt"`
	UpdatedAt   string       `json:"updatedAt"`
}

type TurnOrigin struct {
	GroupID   string `json:"groupId"`
	GroupName string `json:"groupName"`
}

type Handoff struct {
	FromBotID string `json:"fromBotId"`
	ToBotID   string `json:"toBotId"`
}

type CardState string

const (
	CardPending  CardState = "pending"
	CardAllowed  CardState = "allowed"
	CardDenied   CardState = "denied"
	CardAnswered CardState = "answered"
)

type Card struct {
	State   CardState `json:"state"`
	Choices []string  `json:"choices"`
	Answer  string    `json:"answer"`
	BotID   string    `json:"botId"`
}

type AnswerCardRequest struct {
	Answer string `json:"answer"`
}

type TakeoverState string

const (
	TakeoverPending   TakeoverState = "pending"
	TakeoverDone      TakeoverState = "done"
	TakeoverSkipped   TakeoverState = "skipped"
	TakeoverCancelled TakeoverState = "cancelled"
	TakeoverReplaced  TakeoverState = "replaced"
	TakeoverExpired   TakeoverState = "expired"
)

type Takeover struct {
	State TakeoverState `json:"state"`
}

type HoldScreenRequest struct {
	Held bool `json:"held"`
}

type AnswerTakeoverRequest struct {
	Answer TakeoverState `json:"answer"`
}

type Routine struct {
	ID           string `json:"id"`
	BotID        string `json:"botId"`
	Name         string `json:"name"`
	Instructions string `json:"instructions"`
	Schedule     string `json:"schedule"`
	Paused       bool   `json:"paused"`
	NextRunAt    string `json:"nextRunAt"`
}

type UpdateRoutineRequest struct {
	Paused bool `json:"paused"`
}

type Job struct {
	Version   int    `json:"version"`
	Text      string `json:"text"`
	Source    string `json:"source"`
	CreatedAt string `json:"createdAt"`
}

type BotPicture struct {
	Shape string `json:"shape"`
	Eyes  string `json:"eyes"`
	Mouth string `json:"mouth"`
	Color string `json:"color"`
}

type ComputerState string

const (
	ComputerSleeping ComputerState = "sleeping"
	ComputerWaking   ComputerState = "waking"
	ComputerAwake    ComputerState = "awake"
)

type Bot struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Picture     BotPicture    `json:"picture"`
	Label       string        `json:"label"`
	SessionID   string        `json:"sessionId"`
	Pinned      bool          `json:"pinned"`
	Hidden      bool          `json:"hidden"`
	Job         Job           `json:"job"`
	Running     bool          `json:"running"`
	Computer    ComputerState `json:"computer"`
	LastReply   string        `json:"lastReply"`
	LastReplyAt string        `json:"lastReplyAt"`
	WorkingIn   string        `json:"workingIn"`
	NeedsYou    bool          `json:"needsYou"`
	CreatedAt   string        `json:"createdAt"`
	UpdatedAt   string        `json:"updatedAt"`
}

type CreateBotRequest struct {
	Name         string            `json:"name"`
	Picture      *BotPicture       `json:"picture,omitempty"`
	Harness      string            `json:"harness"`
	Model        string            `json:"model"`
	ModelOptions map[string]string `json:"modelOptions"`
}

type UpdateBotRequest struct {
	Name    *string     `json:"name,omitempty"`
	Picture *BotPicture `json:"picture,omitempty"`
	Label   *string     `json:"label,omitempty"`
	Pinned  *bool       `json:"pinned,omitempty"`
	Hidden  *bool       `json:"hidden,omitempty"`
}

type BotMemory struct {
	Text  string `json:"text"`
	Bytes int    `json:"bytes"`
	Limit int    `json:"limit"`
}

type ToolCall struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Kind      string   `json:"kind"`
	Status    string   `json:"status"`
	Input     string   `json:"input"`
	Output    string   `json:"output"`
	Diffs     []Diff   `json:"diffs"`
	Locations []string `json:"locations"`
}

type Diff struct {
	Path    string `json:"path"`
	OldText string `json:"oldText"`
	NewText string `json:"newText"`
}

type PlanEntry struct {
	Content  string `json:"content"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

type CreateSessionRequest struct {
	ProjectID    string            `json:"projectId"`
	Location     string            `json:"location"`
	Branch       string            `json:"branch"`
	BaseBranch   string            `json:"baseBranch"`
	Harness      string            `json:"harness"`
	Model        string            `json:"model"`
	ModelOptions map[string]string `json:"modelOptions"`
}

type SelectionRequest struct {
	Harness      string            `json:"harness"`
	Model        string            `json:"model"`
	ModelOptions map[string]string `json:"modelOptions"`
}

type HarnessChoice struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	IsDefault   bool   `json:"isDefault"`
}

type HarnessOption struct {
	ID      string          `json:"id"`
	Label   string          `json:"label"`
	Choices []HarnessChoice `json:"choices"`
}

type HarnessModel struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	IsDefault bool            `json:"isDefault"`
	Options   []HarnessOption `json:"options"`
}

type SlashCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type HarnessCatalog struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Available     bool           `json:"available"`
	Problem       string         `json:"problem"`
	Models        []HarnessModel `json:"models"`
	SlashCommands []SlashCommand `json:"slashCommands"`
}

type RunCommandRequest struct {
	Name string `json:"name"`
}

type Attachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	Size     int    `json:"size"`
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

type DiffScope string

const (
	DiffUncommitted DiffScope = "uncommitted"
	DiffBranch      DiffScope = "branch"
)

type SessionDiff struct {
	Scope        DiffScope `json:"scope"`
	IsRepository bool      `json:"isRepository"`
	BaseRef      string    `json:"baseRef"`
	Patch        string    `json:"patch"`
	Truncated    bool      `json:"truncated"`
}

type FileEntry struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	IsDirectory bool   `json:"isDirectory"`
	Size        int64  `json:"size"`
}

type FileListing struct {
	Path    string      `json:"path"`
	Entries []FileEntry `json:"entries"`
}

type FileContent struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Revision string `json:"revision"`
	Size     int64  `json:"size"`
	Editable bool   `json:"editable"`
}

type SaveFileRequest struct {
	Content      string `json:"content"`
	BaseRevision string `json:"baseRevision"`
}

type SaveFileConflict struct {
	Error   string      `json:"error"`
	Current FileContent `json:"current"`
}

type FileIndex struct {
	Paths []string `json:"paths"`
}

type Terminal struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Title     string `json:"title"`
	Running   bool   `json:"running"`
	ExitCode  int    `json:"exitCode"`
	CreatedAt string `json:"createdAt"`
}

type OpenTerminalRequest struct {
	Columns int `json:"columns"`
	Rows    int `json:"rows"`
}

type TerminalControl struct {
	Type     string `json:"type"`
	Columns  int    `json:"columns,omitempty"`
	Rows     int    `json:"rows,omitempty"`
	ExitCode int    `json:"exitCode,omitempty"`
}

type SendMessageRequest struct {
	Text          string   `json:"text"`
	AttachmentIDs []string `json:"attachmentIds"`
}

type Group struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	SessionID     string   `json:"sessionId"`
	BotIDs        []string `json:"botIds"`
	WaitingBotIDs []string `json:"waitingBotIds"`
	LastMessage   string   `json:"lastMessage"`
	LastSpeakerID string   `json:"lastSpeakerId"`
	LastMessageAt string   `json:"lastMessageAt"`
	NeedsYou      bool     `json:"needsYou"`
	CreatedAt     string   `json:"createdAt"`
	UpdatedAt     string   `json:"updatedAt"`
}

type CreateGroupRequest struct {
	Name   string   `json:"name"`
	BotIDs []string `json:"botIds"`
}

type UpdateGroupRequest struct {
	Name   *string  `json:"name,omitempty"`
	BotIDs []string `json:"botIds,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type EventType string

const (
	EventSessionChanged  EventType = "session.changed"
	EventItemAdded       EventType = "item.added"
	EventItemUpdated     EventType = "item.updated"
	EventItemDelta       EventType = "item.delta"
	EventProjectChanged  EventType = "project.changed"
	EventProjectRemoved  EventType = "project.removed"
	EventTerminalChanged EventType = "terminal.changed"
	EventTerminalRemoved EventType = "terminal.removed"
	EventBotChanged      EventType = "bot.changed"
	EventBotRemoved      EventType = "bot.removed"
	EventRoutinesChanged EventType = "routines.changed"
	EventGroupChanged    EventType = "group.changed"
	EventGroupRemoved    EventType = "group.removed"
)

type Event struct {
	Type      EventType `json:"type"`
	SessionID string    `json:"sessionId,omitempty"`
	ProjectID string    `json:"projectId,omitempty"`
	Project   *Project  `json:"project,omitempty"`
	Session   *Session  `json:"session,omitempty"`
	Item      *Item     `json:"item,omitempty"`
	Terminal  *Terminal `json:"terminal,omitempty"`
	Bot       *Bot      `json:"bot,omitempty"`
	BotID     string    `json:"botId,omitempty"`
	Routines  []Routine `json:"routines,omitempty"`
	Group     *Group    `json:"group,omitempty"`
	GroupID   string    `json:"groupId,omitempty"`
	ItemID    string    `json:"itemId,omitempty"`
	Text      string    `json:"text,omitempty"`
}
