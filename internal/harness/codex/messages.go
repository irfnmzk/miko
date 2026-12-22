package codex

import "encoding/json"

const (
	methodInitialize      = "initialize"
	methodInitialized     = "initialized"
	methodThreadStart     = "thread/start"
	methodThreadResume    = "thread/resume"
	methodTurnStart       = "turn/start"
	methodTurnSteer       = "turn/steer"
	methodTurnInterrupt   = "turn/interrupt"
	methodCompactStart    = "thread/compact/start"
	methodModelList       = "model/list"
	methodAccountRead     = "account/read"
	methodRateLimitsRead  = "account/rateLimits/read"
	noticeTurnStarted     = "turn/started"
	noticeTurnCompleted   = "turn/completed"
	noticeItemStarted     = "item/started"
	noticeItemCompleted   = "item/completed"
	noticeMessageDelta    = "item/agentMessage/delta"
	noticeReasoningDelta  = "item/reasoning/summaryTextDelta"
	noticePlanUpdated     = "turn/plan/updated"
	noticeTokenUsage      = "thread/tokenUsage/updated"
	noticeRateLimits      = "account/rateLimits/updated"
	itemUserMessage       = "userMessage"
	itemMCPToolCall       = "mcpToolCall"
	itemContextCompaction = "contextCompaction"
	turnCompleted         = "completed"
	turnInterrupted       = "interrupted"
	toolInProgress        = "inProgress"
	toolFailed            = "failed"
	codexLimitID          = "codex"
	statusRunning         = "in_progress"
	statusDone            = "completed"
	statusFailed          = "failed"
	planInProgress        = "inProgress"
	planStatusInProgress  = "in_progress"
	inputTypeText         = "text"
	inputTypeImage        = "image"
)

type initializeParams struct {
	ClientInfo   clientInfo         `json:"clientInfo"`
	Capabilities clientCapabilities `json:"capabilities"`
}

type clientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type clientCapabilities struct {
	ExperimentalAPI bool `json:"experimentalApi"`
}

type initializeResult struct {
	UserAgent string `json:"userAgent"`
}

type threadParams struct {
	ThreadID              string         `json:"threadId,omitempty"`
	Cwd                   string         `json:"cwd"`
	Config                map[string]any `json:"config"`
	ApprovalPolicy        string         `json:"approvalPolicy"`
	Sandbox               string         `json:"sandbox"`
	DeveloperInstructions string         `json:"developerInstructions"`
	Model                 string         `json:"model,omitempty"`
}

type threadResult struct {
	Thread struct {
		ID string `json:"id"`
	} `json:"thread"`
}

type userInput struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URL  string `json:"url,omitempty"`
}

type turnStartParams struct {
	ThreadID            string      `json:"threadId"`
	Input               []userInput `json:"input"`
	Model               string      `json:"model,omitempty"`
	Effort              string      `json:"effort,omitempty"`
	Summary             string      `json:"summary"`
	ClientUserMessageID string      `json:"clientUserMessageId"`
}

type turnSteerParams struct {
	ThreadID            string      `json:"threadId"`
	ExpectedTurnID      string      `json:"expectedTurnId"`
	ClientUserMessageID string      `json:"clientUserMessageId"`
	Input               []userInput `json:"input"`
}

type turnParams struct {
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId,omitempty"`
}

type turnResult struct {
	Turn turnInfo `json:"turn"`
}

type turnInfo struct {
	ID     string     `json:"id"`
	Status string     `json:"status"`
	Error  *turnError `json:"error"`
}

type turnError struct {
	Message string `json:"message"`
}

type threadNotice struct {
	ThreadID string          `json:"threadId"`
	Turn     turnInfo        `json:"turn"`
	Item     json.RawMessage `json:"item"`
	Delta    string          `json:"delta"`
	Plan     []planStep      `json:"plan"`
	Usage    *tokenUsage     `json:"tokenUsage"`
}

type planStep struct {
	Step   string `json:"step"`
	Status string `json:"status"`
}

type tokenUsage struct {
	Total         tokenCount `json:"total"`
	Last          tokenCount `json:"last"`
	ContextWindow int        `json:"modelContextWindow"`
}

type tokenCount struct {
	TotalTokens int `json:"totalTokens"`
}

type threadItem struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	ClientID  string          `json:"clientId"`
	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Status    string          `json:"status"`
	Arguments json.RawMessage `json:"arguments"`
	Result    *toolResult     `json:"result"`
	Error     *turnError      `json:"error"`
}

type toolResult struct {
	Content []resultContent `json:"content"`
}

type resultContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type modelListParams struct {
	Cursor string `json:"cursor,omitempty"`
}

type modelListResult struct {
	Data       []listedModel `json:"data"`
	NextCursor string        `json:"nextCursor"`
}

type listedModel struct {
	ID                        string            `json:"id"`
	DisplayName               string            `json:"displayName"`
	Description               string            `json:"description"`
	Hidden                    bool              `json:"hidden"`
	IsDefault                 bool              `json:"isDefault"`
	DefaultReasoningEffort    string            `json:"defaultReasoningEffort"`
	SupportedReasoningEfforts []reasoningEffort `json:"supportedReasoningEfforts"`
	InputModalities           []string          `json:"inputModalities"`
}

type reasoningEffort struct {
	ReasoningEffort string `json:"reasoningEffort"`
	Description     string `json:"description"`
}

type accountResult struct {
	Account *struct {
		Type     string `json:"type"`
		Email    string `json:"email"`
		PlanType string `json:"planType"`
	} `json:"account"`
}

type rateLimitsNotice struct {
	RateLimits rateLimitSnapshot `json:"rateLimits"`
}

type rateLimitSnapshot struct {
	LimitID   string      `json:"limitId"`
	Primary   *rateWindow `json:"primary"`
	Secondary *rateWindow `json:"secondary"`
}

type rateWindow struct {
	UsedPercent        float64 `json:"usedPercent"`
	WindowDurationMins int     `json:"windowDurationMins"`
	ResetsAt           int64   `json:"resetsAt"`
}

type mcpListEntry struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}
