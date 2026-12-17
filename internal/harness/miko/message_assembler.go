package miko

import (
	"sort"
	"strings"
)

type messageAssembler struct {
	text      strings.Builder
	reasoning strings.Builder
	calls     map[int]*toolCall
}

func newMessageAssembler() *messageAssembler {
	return &messageAssembler{calls: map[int]*toolCall{}}
}

func (assembler *messageAssembler) add(delta streamDelta, handlers streamHandlers) {
	if delta.Content != "" {
		assembler.text.WriteString(delta.Content)
		if handlers.onText != nil {
			handlers.onText(delta.Content)
		}
	}
	reasoning := delta.ReasoningContent + delta.Reasoning
	if reasoning != "" {
		assembler.reasoning.WriteString(reasoning)
		if handlers.onReasoning != nil {
			handlers.onReasoning(reasoning)
		}
	}
	for _, fragment := range delta.ToolCalls {
		assembler.addToolCall(fragment)
	}
}

func (assembler *messageAssembler) addToolCall(fragment toolCallDelta) {
	call, found := assembler.calls[fragment.Index]
	if !found {
		call = &toolCall{Type: "function"}
		assembler.calls[fragment.Index] = call
	}
	if fragment.ID != "" {
		call.ID = fragment.ID
	}
	call.Function.Name += fragment.Function.Name
	call.Function.Arguments += fragment.Function.Arguments
}

func (assembler *messageAssembler) message() chatMessage {
	message := chatMessage{
		Role:      roleAssistant,
		Content:   textContent(assembler.text.String()),
		ToolCalls: assembler.toolCalls(),
	}
	if reasoning := assembler.reasoning.String(); reasoning != "" {
		message.Reasoning = &reasoning
	}
	return message
}

func (assembler *messageAssembler) toolCalls() []toolCall {
	indexes := make([]int, 0, len(assembler.calls))
	for index := range assembler.calls {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	calls := make([]toolCall, 0, len(indexes))
	for position, index := range indexes {
		call := *assembler.calls[index]
		if call.ID == "" {
			call.ID = generatedCallID(position)
		}
		calls = append(calls, call)
	}
	return calls
}
