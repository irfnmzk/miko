package claude

import "encoding/json"

const (
	typeStreamEvent      = "stream_event"
	typeAssistant        = "assistant"
	typeUser             = "user"
	typeSystem           = "system"
	typeResult           = "result"
	typeControlResponse  = "control_response"
	typeRateLimitEvent   = "rate_limit_event"
	subtypeCompactBound  = "compact_boundary"
	subtypeSuccess       = "success"
	subtypeInterrupted   = "error_during_execution"
	blockText            = "text"
	blockToolUse         = "tool_use"
	blockToolResult      = "tool_result"
	deltaText            = "text_delta"
	deltaThinking        = "thinking_delta"
	eventContentDelta    = "content_block_delta"
	eventMessageStart    = "message_start"
	controlInterrupt     = "interrupt"
	controlSetModel      = "set_model"
	controlApplySettings = "apply_flag_settings"
	controlInitialize    = "initialize"
)

type streamMessage struct {
	Type            string                `json:"type"`
	Subtype         string                `json:"subtype"`
	UUID            string                `json:"uuid"`
	ParentToolUseID *string               `json:"parent_tool_use_id"`
	IsReplay        bool                  `json:"isReplay"`
	Event           json.RawMessage       `json:"event"`
	Message         json.RawMessage       `json:"message"`
	Result          string                `json:"result"`
	IsError         bool                  `json:"is_error"`
	Errors          json.RawMessage       `json:"errors"`
	TotalCostUSD    float64               `json:"total_cost_usd"`
	ModelUsage      map[string]modelUsage `json:"modelUsage"`
	Response        json.RawMessage       `json:"response"`
	RateLimitInfo   json.RawMessage       `json:"rate_limit_info"`
}

type modelUsage struct {
	ContextWindow int `json:"contextWindow"`
}

type messageBody struct {
	Model   string          `json:"model"`
	Content json.RawMessage `json:"content"`
	Usage   *tokenUsage     `json:"usage"`
}

type tokenUsage struct {
	InputTokens              int `json:"input_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	OutputTokens             int `json:"output_tokens"`
}

func (usage tokenUsage) contextTokens() int {
	return usage.InputTokens + usage.CacheCreationInputTokens + usage.CacheReadInputTokens + usage.OutputTokens
}

type contentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

type streamEvent struct {
	Type    string       `json:"type"`
	Delta   eventDelta   `json:"delta"`
	Message *messageBody `json:"message"`
}

type eventDelta struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Thinking string `json:"thinking"`
}

type controlResponse struct {
	Subtype   string          `json:"subtype"`
	RequestID string          `json:"request_id"`
	Error     string          `json:"error"`
	Response  json.RawMessage `json:"response"`
}

type userMessage struct {
	Type            string      `json:"type"`
	UUID            string      `json:"uuid"`
	SessionID       string      `json:"session_id"`
	ParentToolUseID *string     `json:"parent_tool_use_id"`
	Priority        string      `json:"priority,omitempty"`
	Message         userContent `json:"message"`
}

type userContent struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type controlRequest struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
	Request   any    `json:"request"`
}

func jsonList(raw json.RawMessage, target *[]string) bool {
	return json.Unmarshal(raw, target) == nil
}
