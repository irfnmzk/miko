package api

type Session struct {
	ID           string              `json:"id"`
	Title        string              `json:"title"`
	Location     string              `json:"location"`
	Cwd          string              `json:"cwd"`
	Harness      string              `json:"harness"`
	Model        string              `json:"model"`
	ModelOptions map[string]string   `json:"modelOptions"`
	Running      bool                `json:"running"`
	CanSteer     bool                `json:"canSteer"`
	Background   []BackgroundCommand `json:"background"`
	CreatedAt    string              `json:"createdAt"`
	UpdatedAt    string              `json:"updatedAt"`
}

type BackgroundCommand struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Line      string `json:"line"`
	StartedAt string `json:"startedAt"`
}

type ItemKind string

const (
	ItemMessage    ItemKind = "message"
	ItemThought    ItemKind = "thought"
	ItemToolCall   ItemKind = "tool_call"
	ItemPlan       ItemKind = "plan"
	ItemNotice     ItemKind = "notice"
	ItemError      ItemKind = "error"
	ItemTakeover   ItemKind = "takeover"
	ItemHandoff    ItemKind = "handoff"
	ItemBotMessage ItemKind = "bot_message"
	ItemApproval   ItemKind = "approval"
	ItemQuestion   ItemKind = "question"
	ItemConnection ItemKind = "connection"
	ItemSignIn     ItemKind = "sign_in"
	ItemComputer   ItemKind = "computer"
)

type Item struct {
	ID          string          `json:"id"`
	SessionID   string          `json:"sessionId"`
	Kind        ItemKind        `json:"kind"`
	Role        string          `json:"role"`
	Text        string          `json:"text"`
	ToolCall    *ToolCall       `json:"toolCall,omitempty"`
	Attachments []Attachment    `json:"attachments,omitempty"`
	Plan        []PlanEntry     `json:"plan,omitempty"`
	Takeover    *Takeover       `json:"takeover,omitempty"`
	Routine     string          `json:"routine,omitempty"`
	Watcher     string          `json:"watcher,omitempty"`
	Thread      *ThreadMention  `json:"thread,omitempty"`
	BotID       string          `json:"botId,omitempty"`
	MemberID    string          `json:"memberId,omitempty"`
	Files       []string        `json:"files,omitempty"`
	Handoff     *Handoff        `json:"handoff,omitempty"`
	BotMessage  *BotMessage     `json:"botMessage,omitempty"`
	Card        *Card           `json:"card,omitempty"`
	Connection  *ConnectionCard `json:"connection,omitempty"`
	Computer    *ComputerCard   `json:"computer,omitempty"`
	Secret      *SecretCard     `json:"secret,omitempty"`
	Steered     bool            `json:"steered,omitempty"`
	Aside       bool            `json:"aside,omitempty"`
	CreatedAt   string          `json:"createdAt"`
	UpdatedAt   string          `json:"updatedAt"`
}

type Handoff struct {
	FromBotID string `json:"fromBotId"`
	ToBotID   string `json:"toBotId"`
}

type WaitingItem struct {
	ItemID    string   `json:"itemId"`
	SessionID string   `json:"sessionId"`
	ThreadID  string   `json:"threadId"`
	TaskID    string   `json:"taskId"`
	TaskTitle string   `json:"taskTitle"`
	Kind      ItemKind `json:"kind"`
	Text      string   `json:"text"`
}

type BotMessageDirection string

const (
	BotMessageSent     BotMessageDirection = "sent"
	BotMessageReceived BotMessageDirection = "received"
	BotMessageReply    BotMessageDirection = "reply"
	BotMessageAnswered BotMessageDirection = "answered"
)

type BotMessage struct {
	FromBotID string              `json:"fromBotId"`
	ToBotID   string              `json:"toBotId"`
	Direction BotMessageDirection `json:"direction"`
	Automatic bool                `json:"automatic,omitempty"`
}

type CardState string

const (
	CardPending  CardState = "pending"
	CardAllowed  CardState = "allowed"
	CardDenied   CardState = "denied"
	CardAnswered CardState = "answered"
	CardDone     CardState = "done"
	CardSkipped  CardState = "skipped"
)

type Card struct {
	State     CardState    `json:"state"`
	Choices   []string     `json:"choices"`
	Answer    string       `json:"answer"`
	BotID     string       `json:"botId"`
	Tool      string       `json:"tool,omitempty"`
	Arguments string       `json:"arguments,omitempty"`
	SignIn    *SignInLink  `json:"signIn,omitempty"`
	Icon      string       `json:"icon,omitempty"`
	Command   *CardCommand `json:"command,omitempty"`
	Proposal  bool         `json:"proposal,omitempty"`

	CanAlwaysAllow bool `json:"canAlwaysAllow,omitempty"`
	AlwaysAllowed  bool `json:"alwaysAllowed,omitempty"`
}

type CardCommand struct {
	Line      string `json:"line"`
	Directory string `json:"directory"`
	Reason    string `json:"reason"`
}

type SignInLink struct {
	Service string `json:"service"`
	URL     string `json:"url"`
	Domain  string `json:"domain"`
	Reason  string `json:"reason"`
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
	BotID string        `json:"botId"`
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

type Watcher struct {
	ID            string `json:"id"`
	BotID         string `json:"botId"`
	Name          string `json:"name"`
	Tool          string `json:"tool"`
	Instruction   string `json:"instruction"`
	Schedule      string `json:"schedule"`
	Paused        bool   `json:"paused"`
	PausedReason  string `json:"pausedReason"`
	LastError     string `json:"lastError"`
	LastCheckedAt string `json:"lastCheckedAt"`
	NextCheckAt   string `json:"nextCheckAt"`
	Sleeping      bool   `json:"sleeping"`
}

type UpdateWatcherRequest struct {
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
	ComputerOnPC     ComputerState = "pc"
)

type Bot struct {
	ID              string        `json:"id"`
	OwnerID         string        `json:"ownerId"`
	Name            string        `json:"name"`
	Picture         BotPicture    `json:"picture"`
	Label           string        `json:"label"`
	SessionID       string        `json:"sessionId"`
	Pinned          bool          `json:"pinned"`
	Hidden          bool          `json:"hidden"`
	SectionID       string        `json:"sectionId"`
	Position        int           `json:"position"`
	Shared          bool          `json:"shared"`
	SharedWith      []string      `json:"sharedWith,omitempty"`
	SharedWithAll   bool          `json:"sharedWithAll"`
	Job             Job           `json:"job"`
	Running         bool          `json:"running"`
	Computer        ComputerState `json:"computer"`
	ComputerID      string        `json:"computerId"`
	Move            *BotMove      `json:"move,omitempty"`
	ComputerStep    string        `json:"computerStep"`
	ComputerProblem string        `json:"computerProblem"`
	Save            BotSave       `json:"save"`
	LastReply       string        `json:"lastReply"`
	LastReplyAt     string        `json:"lastReplyAt"`
	WorkingIn       string        `json:"workingIn"`
	NeedsYou        bool          `json:"needsYou"`
	Waiting         []WaitingItem `json:"waiting"`
	CreatedAt       string        `json:"createdAt"`
	UpdatedAt       string        `json:"updatedAt"`
}

type BotSave struct {
	SavedAt string `json:"savedAt"`
	Bytes   int64  `json:"bytes"`
	Files   int    `json:"files"`
	Error   string `json:"error"`
}

type CreateBotRequest struct {
	Name         string            `json:"name"`
	Picture      *BotPicture       `json:"picture,omitempty"`
	Harness      string            `json:"harness"`
	Model        string            `json:"model"`
	ModelOptions map[string]string `json:"modelOptions"`
}

type UpdateBotRequest struct {
	Name         *string     `json:"name,omitempty"`
	Picture      *BotPicture `json:"picture,omitempty"`
	Label        *string     `json:"label,omitempty"`
	Pinned       *bool       `json:"pinned,omitempty"`
	Hidden       *bool       `json:"hidden,omitempty"`
	SectionID    *string     `json:"sectionId,omitempty"`
	ShareWith    []string    `json:"shareWith,omitempty"`
	ShareWithAll *bool       `json:"shareWithAll,omitempty"`
}

type BotOrderRequest struct {
	Pinned    bool     `json:"pinned"`
	SectionID string   `json:"sectionId"`
	BotIDs    []string `json:"botIds"`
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
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	IsDefault        bool            `json:"isDefault"`
	CreditMultiplier float64         `json:"creditMultiplier"`
	Logo             string          `json:"logo"`
	Images           bool            `json:"images"`
	Options          []HarnessOption `json:"options"`
}

type SlashCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type HarnessCatalog struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	CostUnit      string         `json:"costUnit"`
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

type SendMessageRequest struct {
	Text          string   `json:"text"`
	AttachmentIDs []string `json:"attachmentIds"`
}

type Section struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}

type CreateSectionRequest struct {
	Name string `json:"name"`
}

type UpdateSectionRequest struct {
	Name string `json:"name"`
}

type ErrorResponse struct {
	Error string    `json:"error"`
	Code  ErrorCode `json:"code,omitempty"`
}

type ErrorCode string

const (
	ErrorBotsWorking ErrorCode = "bots-working"
	ErrorNeedsForce  ErrorCode = "needs-force"
)

type EventType string

const (
	EventSessionChanged     EventType = "session.changed"
	EventItemAdded          EventType = "item.added"
	EventItemUpdated        EventType = "item.updated"
	EventItemDelta          EventType = "item.delta"
	EventBotChanged         EventType = "bot.changed"
	EventBotRemoved         EventType = "bot.removed"
	EventRoutinesChanged    EventType = "routines.changed"
	EventWatchersChanged    EventType = "watchers.changed"
	EventSectionsChanged    EventType = "sections.changed"
	EventConnectionsChanged EventType = "connections.changed"
	EventComputersChanged   EventType = "computers.changed"
	EventMembersChanged     EventType = "members.changed"
	EventUsageChanged       EventType = "usage.changed"
	EventHarnessesChanged   EventType = "harnesses.changed"
)

type Event struct {
	Type      EventType   `json:"type"`
	SessionID string      `json:"sessionId,omitempty"`
	Session   *Session    `json:"session,omitempty"`
	Item      *Item       `json:"item,omitempty"`
	Bot       *Bot        `json:"bot,omitempty"`
	BotID     string      `json:"botId,omitempty"`
	Routines  []Routine   `json:"routines,omitempty"`
	Watchers  []Watcher   `json:"watchers,omitempty"`
	Tasks     []Task      `json:"tasks,omitempty"`
	Sections  []Section   `json:"sections,omitempty"`
	ItemID    string      `json:"itemId,omitempty"`
	Text      string      `json:"text,omitempty"`
	Notice    *PushNotice `json:"notice,omitempty"`
}

type ConnectionStatus string

const (
	ConnectionConnected   ConnectionStatus = "connected"
	ConnectionNeedsSignIn ConnectionStatus = "needs_sign_in"
	ConnectionError       ConnectionStatus = "error"
)

type ConnectionAuthKind string

const (
	ConnectionAuthNone  ConnectionAuthKind = "none"
	ConnectionAuthOAuth ConnectionAuthKind = "oauth"
)

type ToolRule string

const (
	ToolAsk   ToolRule = "ask"
	ToolAllow ToolRule = "allow"
	ToolBlock ToolRule = "block"
)

type Connection struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Title        string             `json:"title"`
	URL          string             `json:"url"`
	Domain       string             `json:"domain"`
	Icon         string             `json:"icon"`
	Website      string             `json:"website"`
	AuthKind     ConnectionAuthKind `json:"authKind"`
	Status       ConnectionStatus   `json:"status"`
	LastError    string             `json:"lastError"`
	ToolCount    int                `json:"toolCount"`
	ChangedTools int                `json:"changedTools"`
	BotIDs       []string           `json:"botIds"`
}

type ConnectionTool struct {
	Name         string   `json:"name"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	WriteLooking bool     `json:"writeLooking"`
	Rule         ToolRule `json:"rule"`
	Changed      bool     `json:"changed"`
}

type ConnectionDetails struct {
	Connection Connection       `json:"connection"`
	Tools      []ConnectionTool `json:"tools"`
}

type ConnectionCardKind string

const (
	ConnectionCardConnect ConnectionCardKind = "connect"
	ConnectionCardAccess  ConnectionCardKind = "access"
)

type ConnectionCardState string

const (
	ConnectionCardPending   ConnectionCardState = "pending"
	ConnectionCardConnected ConnectionCardState = "connected"
	ConnectionCardAllowed   ConnectionCardState = "allowed"
	ConnectionCardDenied    ConnectionCardState = "denied"
	ConnectionCardDismissed ConnectionCardState = "dismissed"
)

type ConnectionCard struct {
	ProposalID   string              `json:"proposalId"`
	Kind         ConnectionCardKind  `json:"kind"`
	State        ConnectionCardState `json:"state"`
	BotID        string              `json:"botId"`
	Title        string              `json:"title"`
	Icon         string              `json:"icon"`
	Domain       string              `json:"domain"`
	AuthKind     ConnectionAuthKind  `json:"authKind"`
	Reason       string              `json:"reason"`
	FoundAt      string              `json:"foundAt"`
	ConnectionID string              `json:"connectionId"`
}

type ServerCheck struct {
	URL      string             `json:"url"`
	Title    string             `json:"title"`
	Icon     string             `json:"icon"`
	Domain   string             `json:"domain"`
	AuthKind ConnectionAuthKind `json:"authKind"`
}

type CheckServerRequest struct {
	URL string `json:"url"`
}

type ConnectRequest struct {
	URL    string `json:"url"`
	Origin string `json:"origin"`
}

type ConnectResponse struct {
	Connection   *Connection `json:"connection,omitempty"`
	AuthorizeURL string      `json:"authorizeUrl,omitempty"`
	SignInID     string      `json:"signInId,omitempty"`
}

type ReconnectRequest struct {
	Origin string `json:"origin"`
}

type SetToolRuleRequest struct {
	Rule ToolRule `json:"rule"`
}

type SignInStatus string

const (
	SignInWaiting  SignInStatus = "waiting"
	SignInFinished SignInStatus = "finished"
	SignInFailed   SignInStatus = "failed"
)

type SignInState struct {
	Status     SignInStatus `json:"status"`
	Error      string       `json:"error,omitempty"`
	Connection *Connection  `json:"connection,omitempty"`
}

type AboutResponse struct {
	Version  string `json:"version"`
	Revision string `json:"revision"`
	BuiltAt  string `json:"builtAt"`
}

type MachineKind string

const (
	MachineLocal MachineKind = "local"
	MachineSSH   MachineKind = "ssh"
	MachineCloud MachineKind = "cloud"
)

type Machine struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Kind             MachineKind `json:"kind"`
	Host             string      `json:"host"`
	Port             int         `json:"port"`
	User             string      `json:"user"`
	Runtime          string      `json:"runtime"`
	Fingerprint      string      `json:"fingerprint"`
	CPUs             float64     `json:"cpus"`
	MemoryMB         int         `json:"memoryMb"`
	AssignedCPUs     float64     `json:"assignedCpus"`
	AssignedMemoryMB int         `json:"assignedMemoryMb"`
	RoomCPUs         float64     `json:"roomCpus"`
	RoomMemoryMB     int         `json:"roomMemoryMb"`
	CreatedAt        string      `json:"createdAt"`
}

type MachineAccess struct {
	PublicKey string `json:"publicKey"`
	Command   string `json:"command"`
}

type ScanMachineRequest struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type ScanMachineResponse struct {
	HostKey     string `json:"hostKey"`
	Fingerprint string `json:"fingerprint"`
}

type CreateMachineRequest struct {
	Name    string `json:"name"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	User    string `json:"user"`
	Runtime string `json:"runtime"`
	HostKey string `json:"hostKey"`
}

type RemovedImages struct {
	Removed int `json:"removed"`
}

type MachineCheck struct {
	Online  bool   `json:"online"`
	Message string `json:"message"`
}

type ComputerStatus string

const (
	ComputerActive   ComputerStatus = "active"
	ComputerReleased ComputerStatus = "released"
	ComputerArchived ComputerStatus = "archived"
	ComputerWaiting  ComputerStatus = "waiting"
	ComputerOnline   ComputerStatus = "online"
	ComputerOffline  ComputerStatus = "offline"
	ComputerAsleep   ComputerStatus = "asleep"
	ComputerStarting ComputerStatus = "starting"
)

type Computer struct {
	ID         string         `json:"id"`
	OwnerID    string         `json:"ownerId"`
	Name       string         `json:"name"`
	MachineID  string         `json:"machineId"`
	Standalone bool           `json:"standalone"`
	PC         bool           `json:"pc"`
	CPUs       float64        `json:"cpus"`
	MemoryMB   int            `json:"memoryMb"`
	Status     ComputerStatus `json:"status"`
	Outdated   bool           `json:"outdated"`
	Problem    string         `json:"problem"`
	Step       string         `json:"step"`
	BotIDs     []string       `json:"botIds"`
	CreatedAt  string         `json:"createdAt"`
}

type CreateComputerRequest struct {
	Name      string  `json:"name"`
	MachineID string  `json:"machineId"`
	CPUs      float64 `json:"cpus"`
	MemoryMB  int     `json:"memoryMb"`
}

type UpdateComputerRequest struct {
	CPUs     float64 `json:"cpus"`
	MemoryMB int     `json:"memoryMb"`
}

type RenameComputerRequest struct {
	Name string `json:"name"`
}

type CreateStandaloneRequest struct {
	Name string `json:"name"`
}

type UpdateStep struct {
	Title   string `json:"title"`
	Command string `json:"command"`
}

type ImageUpdate struct {
	Image      string       `json:"image"`
	Docker     []UpdateStep `json:"docker"`
	Podman     []UpdateStep `json:"podman"`
	Kubernetes []UpdateStep `json:"kubernetes"`
}

type StandaloneJoin struct {
	Computer   Computer `json:"computer"`
	JoinToken  string   `json:"joinToken"`
	ExpiresAt  string   `json:"expiresAt"`
	Docker     string   `json:"docker"`
	Podman     string   `json:"podman"`
	Kubernetes string   `json:"kubernetes"`
}

type RegisterPCRequest struct {
	Name string `json:"name"`
}

type PCJoin struct {
	Computer  Computer `json:"computer"`
	JoinToken string   `json:"joinToken"`
}

type BrowserViewKind string

const (
	BrowserViewFrame  BrowserViewKind = "frame"
	BrowserViewTabs   BrowserViewKind = "tabs"
	BrowserViewClosed BrowserViewKind = "closed"
	BrowserViewError  BrowserViewKind = "error"
)

type BrowserView struct {
	Type    BrowserViewKind `json:"type"`
	Frame   string          `json:"frame,omitempty"`
	Width   int             `json:"width,omitempty"`
	Height  int             `json:"height,omitempty"`
	Tabs    []BrowserTab    `json:"tabs,omitempty"`
	Visible bool            `json:"visible"`
	Error   string          `json:"error,omitempty"`
}

type BrowserTab struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

type BrowserInputKind string

const (
	BrowserInputMouse     BrowserInputKind = "mouse"
	BrowserInputWheel     BrowserInputKind = "wheel"
	BrowserInputKey       BrowserInputKind = "key"
	BrowserInputText      BrowserInputKind = "text"
	BrowserInputNavigate  BrowserInputKind = "navigate"
	BrowserInputBack      BrowserInputKind = "back"
	BrowserInputForward   BrowserInputKind = "forward"
	BrowserInputReload    BrowserInputKind = "reload"
	BrowserInputSelectTab BrowserInputKind = "select-tab"
	BrowserInputNewTab    BrowserInputKind = "new-tab"
	BrowserInputCloseTab  BrowserInputKind = "close-tab"
)

type BrowserInput struct {
	Type       BrowserInputKind `json:"type"`
	Event      string           `json:"event,omitempty"`
	X          float64          `json:"x,omitempty"`
	Y          float64          `json:"y,omitempty"`
	Button     string           `json:"button,omitempty"`
	ClickCount int              `json:"clickCount,omitempty"`
	DeltaX     float64          `json:"deltaX,omitempty"`
	DeltaY     float64          `json:"deltaY,omitempty"`
	Key        string           `json:"key,omitempty"`
	Code       string           `json:"code,omitempty"`
	Text       string           `json:"text,omitempty"`
	Modifiers  int              `json:"modifiers,omitempty"`
	URL        string           `json:"url,omitempty"`
	TabID      string           `json:"tabId,omitempty"`
}

type BrowserWindowRequest struct {
	Visible bool `json:"visible"`
}

type ComputerCardAction string

const (
	ComputerCardCreate  ComputerCardAction = "create"
	ComputerCardJoin    ComputerCardAction = "join"
	ComputerCardResize  ComputerCardAction = "resize"
	ComputerCardMove    ComputerCardAction = "move"
	ComputerCardRelease ComputerCardAction = "release"
)

type ComputerCardState string

const (
	ComputerCardPending  ComputerCardState = "pending"
	ComputerCardWorking  ComputerCardState = "working"
	ComputerCardDone     ComputerCardState = "done"
	ComputerCardFailed   ComputerCardState = "failed"
	ComputerCardRejected ComputerCardState = "rejected"
	ComputerCardReplaced ComputerCardState = "replaced"
)

type ComputerCard struct {
	RequestID string             `json:"requestId"`
	BotID     string             `json:"botId"`
	Action    ComputerCardAction `json:"action"`
	Computer  string             `json:"computer"`
	State     ComputerCardState  `json:"state"`
	Progress  string             `json:"progress"`
	Error     string             `json:"error"`
}

type MoveStep string

const (
	MovePreparing MoveStep = "preparing"
	MoveCopying   MoveStep = "copying"
	MoveFailed    MoveStep = "failed"
)

type BotMove struct {
	ComputerID  string   `json:"computerId"`
	Step        MoveStep `json:"step"`
	CopiedBytes int64    `json:"copiedBytes"`
	TotalBytes  int64    `json:"totalBytes"`
	Error       string   `json:"error"`
}

type MoveBotRequest struct {
	ComputerID string `json:"computerId"`
}

type Setup struct {
	System   string        `json:"system"`
	Agent    AgentSetup    `json:"agent"`
	Computer ComputerSetup `json:"computer"`
}

type AgentSetup struct {
	Name           string `json:"name"`
	Installed      bool   `json:"installed"`
	SignedIn       bool   `json:"signedIn"`
	Account        string `json:"account"`
	InstallCommand string `json:"installCommand"`
	SignInCommand  string `json:"signInCommand"`
}

type ComputerSetup struct {
	BuiltIn        bool   `json:"builtIn"`
	Ready          bool   `json:"ready"`
	Message        string `json:"message"`
	Runtime        string `json:"runtime"`
	OtherComputers int    `json:"otherComputers"`
}

type Usage struct {
	Available bool           `json:"available"`
	Problem   string         `json:"problem"`
	Agent     string         `json:"agent"`
	Plan      string         `json:"plan"`
	ResetsOn  string         `json:"resetsOn"`
	Used      float64        `json:"used"`
	Included  float64        `json:"included"`
	Percent   float64        `json:"percent"`
	Details   []string       `json:"details"`
	CheckedAt string         `json:"checkedAt"`
	Since     string         `json:"since"`
	Counting  string         `json:"counting"`
	Bots      []Spend        `json:"bots"`
	People    []Spend        `json:"people"`
	Accounts  []AgentAccount `json:"accounts"`
}

type AccountStatus string

const (
	AccountReady    AccountStatus = "ready"
	AccountFull     AccountStatus = "full"
	AccountOut      AccountStatus = "out"
	AccountReserved AccountStatus = "reserved"
)

type AgentAccount struct {
	ID        string        `json:"id"`
	Label     string        `json:"label"`
	Email     string        `json:"email"`
	Reserved  bool          `json:"reserved"`
	Status    AccountStatus `json:"status"`
	Plan      string        `json:"plan"`
	Used      float64       `json:"used"`
	Included  float64       `json:"included"`
	Percent   float64       `json:"percent"`
	ResetsOn  string        `json:"resetsOn"`
	OutUntil  string        `json:"outUntil"`
	Problem   string        `json:"problem"`
	CheckedAt string        `json:"checkedAt"`
	Bots      []string      `json:"bots"`
}

type CreateAgentAccountRequest struct {
	Label string `json:"label"`
	Key   string `json:"key"`
}

type UpdateAgentAccountRequest struct {
	Reserved bool `json:"reserved"`
}

type Spend struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Credits float64 `json:"credits"`
}

type ModelEndpoint struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	BaseURL     string `json:"baseUrl"`
	Provider    string `json:"provider"`
	Logo        string `json:"logo"`
	HasKey      bool   `json:"hasKey"`
	ModelCount  int    `json:"modelCount"`
	PinnedCount int    `json:"pinnedCount"`
	CheckedAt   string `json:"checkedAt"`
	Problem     string `json:"problem"`
}

type EndpointModel struct {
	EndpointID       string  `json:"endpointId"`
	EndpointName     string  `json:"endpointName"`
	ModelID          string  `json:"modelId"`
	SelectionID      string  `json:"selectionId"`
	Name             string  `json:"name"`
	Vendor           string  `json:"vendor"`
	ContextLength    int     `json:"contextLength"`
	InputPerMillion  float64 `json:"inputPerMillion"`
	OutputPerMillion float64 `json:"outputPerMillion"`
	Tools            bool    `json:"tools"`
	Images           bool    `json:"images"`
	Pinned           bool    `json:"pinned"`
	Logo             string  `json:"logo"`
}

type ModelProvider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseUrl"`
	Logo    string `json:"logo"`
}

type CreateModelEndpointRequest struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	BaseURL  string `json:"baseUrl"`
	APIKey   string `json:"apiKey"`
}

type SetModelVisionRequest struct {
	ModelID string `json:"modelId"`
	Images  bool   `json:"images"`
}

type PinEndpointModelRequest struct {
	ModelID string `json:"modelId"`
	Pinned  bool   `json:"pinned"`
}

type DollarSpending struct {
	Since  string  `json:"since"`
	Total  float64 `json:"total"`
	Bots   []Spend `json:"bots"`
	People []Spend `json:"people"`
}

type CLIStatus struct {
	Installed      bool       `json:"installed"`
	SignedIn       bool       `json:"signedIn"`
	Account        string     `json:"account"`
	Plan           string     `json:"plan"`
	InstallCommand string     `json:"installCommand"`
	SignInCommand  string     `json:"signInCommand"`
	Limits         []CLILimit `json:"limits"`
}

type CLILimit struct {
	Kind     string  `json:"kind"`
	Name     string  `json:"name"`
	Percent  float64 `json:"percent"`
	ResetsAt string  `json:"resetsAt"`
	Reached  bool    `json:"reached"`
}

type AuthStatus struct {
	SignedIn     bool   `json:"signedIn"`
	DesktopSetup bool   `json:"desktopSetup"`
	Unreachable  string `json:"unreachable,omitempty"`
}

type ScreenTicket struct {
	Ticket string `json:"ticket"`
}

type AppPairing struct {
	Token string `json:"token"`
}

type PairRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type PairingCode struct {
	Code      string `json:"code"`
	ExpiresAt string `json:"expiresAt"`
}

type AuthSession struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"createdAt"`
	LastSeenAt string `json:"lastSeenAt"`
	Current    bool   `json:"current"`
}

type MemberRole string

const (
	MemberRoleOwner  MemberRole = "owner"
	MemberRoleMember MemberRole = "member"
)

type Me struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Role          MemberRole   `json:"role"`
	WorkspaceName string       `json:"workspaceName"`
	Limits        MemberLimits `json:"limits"`
	Usage         MemberUsage  `json:"usage"`
	Hosting       Hosting      `json:"hosting"`
}

type HostingMode string

const (
	HostingDesktop HostingMode = "desktop"
	HostingServer  HostingMode = "server"
)

type Hosting struct {
	Mode                HostingMode `json:"mode"`
	Members             bool        `json:"members"`
	Devices             bool        `json:"devices"`
	StandaloneComputers bool        `json:"standaloneComputers"`
	LocalMachine        bool        `json:"localMachine"`
	RegisterPC          bool        `json:"registerPc"`
	PhoneSharing        bool        `json:"phoneSharing"`
}

type TailscaleState string

const (
	TailscaleMissing    TailscaleState = "missing"
	TailscaleStopped    TailscaleState = "stopped"
	TailscaleNoMagicDNS TailscaleState = "no-magic-dns"
	TailscaleReady      TailscaleState = "ready"
)

type SharingNetwork string

const (
	SharingHomeNetwork SharingNetwork = "home"
	SharingTailscale   SharingNetwork = "tailscale"
)

type Sharing struct {
	Network     SharingNetwork `json:"network"`
	Tailscale   TailscaleState `json:"tailscale"`
	HomeAddress string         `json:"homeAddress"`
	On          bool           `json:"on"`
	Address     string         `json:"address"`
	Problem     string         `json:"problem"`
}

type SharingRequest struct {
	On      bool           `json:"on"`
	Network SharingNetwork `json:"network"`
}

type MemberLimits struct {
	Spend       map[string]float64 `json:"spend"`
	Bots        int                `json:"bots"`
	CPUs        float64            `json:"cpus"`
	MemoryMB    int                `json:"memoryMb"`
	Computers   int                `json:"computers"`
	StorageMB   int                `json:"storageMb"`
	Unlimited   bool               `json:"unlimited"`
	SpendResets string             `json:"spendResets"`
}

type MemberUsage struct {
	Spent        map[string]float64 `json:"spent"`
	Bots         int                `json:"bots"`
	CPUs         float64            `json:"cpus"`
	MemoryMB     int                `json:"memoryMb"`
	Computers    int                `json:"computers"`
	StorageBytes int64              `json:"storageBytes"`
}

type Member struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Role      MemberRole    `json:"role"`
	Me        bool          `json:"me"`
	Limits    *MemberLimits `json:"limits,omitempty"`
	Usage     *MemberUsage  `json:"usage,omitempty"`
	CreatedAt string        `json:"createdAt"`
}

type UpdateMeRequest struct {
	Name string `json:"name"`
}

type UpdateWorkspaceRequest struct {
	Name string `json:"name"`
}

type UpdateMemberLimitsRequest struct {
	Spend     map[string]float64 `json:"spend"`
	Bots      int                `json:"bots"`
	CPUs      float64            `json:"cpus"`
	MemoryMB  int                `json:"memoryMb"`
	Computers int                `json:"computers"`
	StorageMB int                `json:"storageMb"`
}
