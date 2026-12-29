package miko

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type toolDeclaration struct {
	Type     string              `json:"type"`
	Function functionDeclaration `json:"function"`
}

type functionDeclaration struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type chatRequest struct {
	Model           string               `json:"model"`
	Messages        []chatMessage        `json:"messages"`
	Tools           []toolDeclaration    `json:"tools,omitempty"`
	Stream          bool                 `json:"stream"`
	StreamOptions   *streamOptions       `json:"stream_options,omitempty"`
	ReasoningEffort string               `json:"reasoning_effort,omitempty"`
	Reasoning       *openRouterReasoning `json:"reasoning,omitempty"`
	Thinking        *thinkingSwitch      `json:"thinking,omitempty"`
	EnableThinking  *bool                `json:"enable_thinking,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type streamChunk struct {
	Choices []streamChoice `json:"choices"`
	Usage   *tokenUsage    `json:"usage"`
	Error   *apiError      `json:"error"`
}

type streamChoice struct {
	Delta        streamDelta `json:"delta"`
	FinishReason string      `json:"finish_reason"`
}

type streamDelta struct {
	Content          string          `json:"content"`
	Reasoning        string          `json:"reasoning"`
	ReasoningContent string          `json:"reasoning_content"`
	ToolCalls        []toolCallDelta `json:"tool_calls"`
}

type toolCallDelta struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type tokenUsage struct {
	PromptTokens         int     `json:"prompt_tokens"`
	CompletionTokens     int     `json:"completion_tokens"`
	Cost                 float64 `json:"cost"`
	PromptCacheHitTokens int     `json:"prompt_cache_hit_tokens"`
	CachedTokens         int     `json:"cached_tokens"`
	PromptTokensDetails  *struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

func (usage tokenUsage) cachedTokens() int {
	cached := usage.CachedTokens
	if usage.PromptCacheHitTokens > 0 {
		cached = usage.PromptCacheHitTokens
	}
	if usage.PromptTokensDetails != nil && usage.PromptTokensDetails.CachedTokens > 0 {
		cached = usage.PromptTokensDetails.CachedTokens
	}
	return min(cached, usage.PromptTokens)
}

type apiError struct {
	Message string `json:"message"`
}

type streamHandlers struct {
	onText      func(text string)
	onReasoning func(text string)
}

type streamResult struct {
	message      chatMessage
	usage        tokenUsage
	finishReason string
}

type endpointClient struct {
	http          *http.Client
	baseURL       string
	apiKey        string
	sessionHeader string
	sessionID     string
}

func (client endpointClient) stream(ctx context.Context, request chatRequest, handlers streamHandlers) (streamResult, error) {
	request.Stream = true
	request.StreamOptions = &streamOptions{IncludeUsage: true}
	response, err := client.post(ctx, "/chat/completions", request)
	if err != nil {
		return streamResult{}, err
	}
	defer response.Body.Close()
	return readStream(response.Body, handlers)
}

func (client endpointClient) post(ctx context.Context, path string, body any) (*http.Response, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.url(path), bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	return client.do(request)
}

func (client endpointClient) get(ctx context.Context, path string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.url(path), nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	return client.do(request)
}

func (client endpointClient) do(request *http.Request) (*http.Response, error) {
	if client.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+client.apiKey)
	}
	if client.sessionHeader != "" && client.sessionID != "" {
		request.Header.Set(client.sessionHeader, client.sessionID)
	}
	response, err := client.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("reach %s: %w", request.URL.Host, err)
	}
	if response.StatusCode >= 300 {
		defer response.Body.Close()
		return nil, statusError(response)
	}
	return response, nil
}

func (client endpointClient) url(path string) string {
	return strings.TrimRight(client.baseURL, "/") + path
}

func statusError(response *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	var wrapped struct {
		Error apiError `json:"error"`
	}
	if json.Unmarshal(body, &wrapped) == nil && wrapped.Error.Message != "" {
		return fmt.Errorf("endpoint answered %d: %s", response.StatusCode, wrapped.Error.Message)
	}
	return fmt.Errorf("endpoint answered %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
}

func readStream(body io.Reader, handlers streamHandlers) (streamResult, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	assembler := newMessageAssembler()
	var result streamResult
	finished := false
	for scanner.Scan() {
		data, isData := strings.CutPrefix(scanner.Text(), "data:")
		data = strings.TrimSpace(data)
		if !isData || data == "" {
			continue
		}
		if data == "[DONE]" {
			finished = true
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return streamResult{}, fmt.Errorf("read stream chunk: %w", err)
		}
		if chunk.Error != nil {
			return streamResult{}, errors.New(chunk.Error.Message)
		}
		if chunk.Usage != nil {
			result.usage = *chunk.Usage
		}
		for _, choice := range chunk.Choices {
			assembler.add(choice.Delta, handlers)
			if choice.FinishReason != "" {
				result.finishReason = choice.FinishReason
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return streamResult{}, fmt.Errorf("read stream: %w", err)
	}
	result.message = assembler.message()
	if result.finishReason == "" && !finished {
		return streamResult{}, errors.New("stream ended without finish_reason")
	}
	return result, checkFinishReason(result.finishReason)
}

func checkFinishReason(reason string) error {
	switch reason {
	case "", "stop", "end", "length", "tool_calls", "function_call":
		return nil
	}
	return fmt.Errorf("provider finish_reason: %s", reason)
}
