package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
	"github.com/irfnmzk/miko/internal/store"
)

const finishLength = "length"

type turnModel struct {
	access Access
	model  store.EndpointModel
	client endpointClient
}

type turn struct {
	agent  *Agent
	state  *sessionState
	model  turnModel
	runner *toolRunner
	cost   float64
}

func (agent *Agent) runTurn(ctx context.Context, state *sessionState, prompt harness.Prompt) (harness.StopReason, error) {
	model, err := agent.turnModel(ctx, state.id)
	if err != nil {
		return "", err
	}
	current, err := agent.newTurn(ctx, state, model)
	if err != nil {
		return "", err
	}
	defer current.reportCost()
	prompt = fitPromptImages(prompt)
	if len(prompt.Images) > 0 && !model.model.Images {
		agent.emit(state.id, harness.Event{Kind: harness.EventNotice, Text: blindModelNotice(model.model.Name, len(prompt.Images))})
	}
	if err := agent.appendMessages(ctx, state.id, userMessage(prompt)); err != nil {
		return "", err
	}
	return current.loop(ctx)
}

func (agent *Agent) newTurn(ctx context.Context, state *sessionState, model turnModel) (*turn, error) {
	tools, err := state.botTools(ctx)
	if err != nil {
		return nil, err
	}
	setup := state.currentSetup()
	machine, err := agent.machineFor(ctx, state.id)
	if err != nil {
		return nil, err
	}
	report := func(call harness.ToolCall) {
		agent.emit(state.id, harness.Event{Kind: harness.EventToolCall, ToolCall: &call})
	}
	place := machinetools.Place{Machine: machine, Cwd: setup.Cwd, Steered: state.steeredSignal, Background: agent.backgroundFor(ctx, state.id), Foreground: agent.foregroundLimit()}
	runner := newToolRunner(place, tools, report)
	return &turn{agent: agent, state: state, model: model, runner: runner}, nil
}

func (agent *Agent) machineFor(ctx context.Context, sessionID string) (harness.Machine, error) {
	if agent.options.Machines == nil {
		return unavailableMachine{reason: "this chat has no computer"}, nil
	}
	machine, err := agent.options.Machines(ctx, sessionID)
	if err != nil {
		return unavailableMachine{reason: err.Error()}, nil
	}
	return machine, nil
}

func (current *turn) loop(ctx context.Context) (harness.StopReason, error) {
	recovered := false
	for step := 0; ; step++ {
		if err := current.takeInSteers(ctx); err != nil {
			return "", err
		}
		if err := current.compactIfFull(ctx); err != nil && ctx.Err() == nil {
			return "", err
		}
		history, err := current.agent.history(ctx, current.state.id)
		if err != nil {
			return "", err
		}
		result, err := current.ask(ctx, history)
		if ctx.Err() != nil {
			return harness.StopCancelled, nil
		}
		if isContextOverflow(err) && !recovered {
			recovered = true
			if err := current.agent.compactNow(ctx, current.state); err != nil {
				return "", err
			}
			continue
		}
		if err != nil {
			return "", err
		}
		current.account(result, len(history))
		calls := result.message.ToolCalls
		results := current.runTools(ctx, step, result.finishReason, calls)
		result.message.Model = current.model.model.ModelID
		if err := current.agent.appendMessages(ctx, current.state.id, append(keptAssistant(result.message), results...)...); err != nil {
			return "", err
		}
		if len(calls) == 0 {
			return harness.StopEndTurn, nil
		}
		if ctx.Err() != nil {
			return harness.StopCancelled, nil
		}
	}
}

func (current *turn) ask(ctx context.Context, history []chatMessage) (streamResult, error) {
	setup := current.state.currentSetup()
	system := systemPrompt(current.model.model.Name, current.model.model.ModelID, current.model.access.Name, setup.Cwd)
	model := current.model.model
	request := chatRequest{
		Model:    model.ModelID,
		Messages: requestMessages(system, history, outgoingOptions{acceptsImages: model.Images, replayFrom: replayModel(model)}),
		Tools:    current.runner.declarations(),
	}
	applyReasoning(&request, current.model.access.Thinking, chosenLevel(model, current.state.chosenReasoning()))
	thoughts := newReasoningGate(func(text string) {
		current.agent.emit(current.state.id, harness.Event{Kind: harness.EventThoughtDelta, Text: text})
	})
	handlers := streamHandlers{
		onText: func(text string) {
			current.agent.emit(current.state.id, harness.Event{Kind: harness.EventTextDelta, Text: text})
		},
		onReasoning: thoughts.add,
	}
	return current.model.client.stream(ctx, request, handlers)
}

func (current *turn) runTools(ctx context.Context, step int, finishReason string, calls []toolCall) []chatMessage {
	if len(calls) == 0 {
		return nil
	}
	if finishReason == finishLength {
		return current.runner.failAll(step, calls, func(call toolCall) string {
			return fmt.Sprintf("Tool call %q was not executed: the response hit the output token limit, so its arguments may be truncated. Re-issue the tool call with complete arguments.", call.Function.Name)
		})
	}
	return current.runner.runAll(ctx, step, calls)
}

func keptAssistant(message chatMessage) []chatMessage {
	if strings.TrimSpace(message.text()) == "" && len(message.ToolCalls) == 0 {
		return nil
	}
	return []chatMessage{message}
}

func (current *turn) account(result streamResult, historyLength int) {
	current.cost += costOf(result.usage, current.model.model)
	tokens := result.usage.PromptTokens + result.usage.CompletionTokens
	if tokens == 0 {
		return
	}
	current.state.mutex.Lock()
	current.state.usage = contextUsage{tokens: tokens, messageCount: historyLength + 1}
	current.state.mutex.Unlock()
	if current.model.model.ContextLength > 0 {
		percent := float64(tokens) / float64(current.model.model.ContextLength) * 100
		current.agent.emit(current.state.id, harness.Event{Kind: harness.EventContextUsage, ContextPercent: percent})
	}
}

func (current *turn) reportCost() {
	if current.cost <= 0 {
		return
	}
	current.agent.emit(current.state.id, harness.Event{Kind: harness.EventTurnCost, Cost: current.cost})
}

func costOf(usage tokenUsage, model store.EndpointModel) float64 {
	if usage.Cost > 0 {
		return usage.Cost
	}
	cached := usage.cachedTokens()
	cachePrice := model.CacheReadPrice
	if cachePrice == 0 {
		cachePrice = model.InputPrice
	}
	uncached := float64(usage.PromptTokens - cached)
	return uncached*model.InputPrice + float64(cached)*cachePrice + float64(usage.CompletionTokens)*model.OutputPrice
}

func (agent *Agent) turnModel(ctx context.Context, sessionID string) (turnModel, error) {
	session, err := agent.options.Store.MikoSession(ctx, sessionID)
	if err != nil {
		return turnModel{}, err
	}
	endpointID, modelID, err := agent.chosenModel(ctx, session.Model)
	if err != nil {
		return turnModel{}, err
	}
	access, err := agent.options.Endpoint(ctx, endpointID)
	if err != nil {
		return turnModel{}, err
	}
	model, found, err := agent.options.Store.EndpointModel(ctx, endpointID, modelID)
	if err != nil {
		return turnModel{}, err
	}
	if !found {
		model = store.EndpointModel{EndpointID: endpointID, ModelID: modelID, Name: modelID}
	}
	client := endpointClient{
		http:          agent.http,
		baseURL:       access.BaseURL,
		apiKey:        access.APIKey,
		sessionHeader: access.SessionHeader,
		sessionID:     sessionID,
	}
	return turnModel{access: access, model: model, client: client}, nil
}

func (agent *Agent) chosenModel(ctx context.Context, selection string) (string, string, error) {
	if endpointID, modelID, found := SplitSelectionID(selection); found {
		return endpointID, modelID, nil
	}
	pinned, err := agent.options.Store.PinnedEndpointModels(ctx)
	if err != nil {
		return "", "", err
	}
	if len(pinned) == 0 {
		return "", "", errNoModel
	}
	return pinned[0].EndpointID, pinned[0].ModelID, nil
}

func SelectionID(endpointID string, modelID string) string {
	return endpointID + "/" + modelID
}

func SplitSelectionID(selection string) (string, string, bool) {
	endpointID, modelID, found := strings.Cut(selection, "/")
	return endpointID, modelID, found && endpointID != "" && modelID != ""
}

func (agent *Agent) history(ctx context.Context, sessionID string) ([]chatMessage, error) {
	stored, err := agent.options.Store.MikoMessages(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	messages := make([]chatMessage, 0, len(stored))
	for _, encoded := range stored {
		var message chatMessage
		if err := json.Unmarshal([]byte(encoded), &message); err != nil {
			return nil, fmt.Errorf("read miko message: %w", err)
		}
		messages = append(messages, message)
	}
	return messages, nil
}

func (agent *Agent) appendMessages(ctx context.Context, sessionID string, messages ...chatMessage) error {
	encoded, err := encodeMessages(messages)
	if err != nil {
		return err
	}
	return agent.options.Store.AppendMikoMessages(context.WithoutCancel(ctx), sessionID, encoded)
}

func encodeMessages(messages []chatMessage) ([]string, error) {
	encoded := make([]string, 0, len(messages))
	for _, message := range messages {
		bytes, err := json.Marshal(message)
		if err != nil {
			return nil, fmt.Errorf("encode miko message: %w", err)
		}
		encoded = append(encoded, string(bytes))
	}
	return encoded, nil
}

var overflowPatterns = []string{
	"context window", "context length", "maximum context", "context_length_exceeded",
	"too many tokens", "prompt is too long", "input is too long", "reduce the length",
}

func isContextOverflow(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	for _, pattern := range overflowPatterns {
		if strings.Contains(text, pattern) {
			return true
		}
	}
	return false
}
