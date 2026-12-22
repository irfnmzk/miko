package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	reserveTokens    = 16384
	keepRecentTokens = 20000
	imageCharacters  = 4800
	toolResultLimit  = 2000
	summaryOpening   = "The conversation history before this point was compacted into the following summary:"
)

const summarizationSystemPrompt = `You are a context summarization assistant. Your task is to read a conversation between a user and an AI assistant, then produce a structured summary following the exact format specified.

Do NOT continue the conversation. Do NOT respond to any questions in the conversation. ONLY output the structured summary.`

const summarizationPrompt = `The messages above are a conversation to summarize. Create a structured context checkpoint summary that another LLM will use to continue the work.

Use this EXACT format:

## Goal
[What is the user trying to accomplish? Can be multiple items if the session covers different tasks.]

## Constraints & Preferences
- [Any constraints, preferences, or requirements mentioned by user]
- [Or "(none)" if none were mentioned]

## Progress
### Done
- [x] [Completed tasks/changes]

### In Progress
- [ ] [Current work]

### Blocked
- [Issues preventing progress, if any]

## Key Decisions
- **[Decision]**: [Brief rationale]

## Next Steps
1. [Ordered list of what should happen next]

## Critical Context
- [Any data, examples, or references needed to continue]
- [Or "(none)" if not applicable]

Keep each section concise. Preserve exact file paths, function names, and error messages.`

const updateSummarizationPrompt = `The messages above are NEW conversation messages to incorporate into the existing summary provided in <previous-summary> tags.

Update the existing structured summary with new information. RULES:
- PRESERVE all existing information from the previous summary
- ADD new progress, decisions, and context from the new messages
- UPDATE the Progress section: move items from "In Progress" to "Done" when completed
- UPDATE "Next Steps" based on what was accomplished
- PRESERVE exact file paths, function names, and error messages
- If something is no longer relevant, you may remove it

Use this EXACT format:

## Goal
[Preserve existing goals, add new ones if the task expanded]

## Constraints & Preferences
- [Preserve existing, add new ones discovered]

## Progress
### Done
- [x] [Include previously done items AND newly completed items]

### In Progress
- [ ] [Current work - update based on progress]

### Blocked
- [Current blockers - remove if resolved]

## Key Decisions
- **[Decision]**: [Brief rationale] (preserve all previous, add new)

## Next Steps
1. [Update based on current state]

## Critical Context
- [Preserve important context, add new if needed]

Keep each section concise. Preserve exact file paths, function names, and error messages.`

func (current *turn) compactIfFull(ctx context.Context) error {
	limit := current.model.model.ContextLength
	if limit <= reserveTokens {
		return nil
	}
	history, err := current.agent.history(ctx, current.state.id)
	if err != nil {
		return err
	}
	if current.state.contextTokens(history) <= limit-reserveTokens {
		return nil
	}
	return current.agent.compact(ctx, current.state, current.model, history)
}

func (state *sessionState) contextTokens(history []chatMessage) int {
	state.mutex.Lock()
	usage := state.usage
	state.mutex.Unlock()
	if usage.messageCount > len(history) {
		return estimateTokens(history)
	}
	return usage.tokens + estimateTokens(history[usage.messageCount:])
}

func (agent *Agent) compactNow(ctx context.Context, state *sessionState) error {
	model, err := agent.turnModel(ctx, state.id)
	if err != nil {
		return err
	}
	history, err := agent.history(ctx, state.id)
	if err != nil {
		return err
	}
	return agent.compact(ctx, state, model, history)
}

func (agent *Agent) compact(ctx context.Context, state *sessionState, model turnModel, history []chatMessage) error {
	previous, start := previousSummary(history)
	cut := cutPoint(history, start)
	if cut <= start {
		return nil
	}
	summary, err := summarize(ctx, model, history[start:cut], previous)
	if err != nil {
		return fmt.Errorf("compact the chat: %w", err)
	}
	summary += fileLists(history[:cut])
	kept := append([]chatMessage{summaryMessage(summary)}, history[cut:]...)
	encoded, err := encodeMessages(kept)
	if err != nil {
		return err
	}
	if err := agent.options.Store.ReplaceMikoMessages(context.WithoutCancel(ctx), state.id, encoded); err != nil {
		return err
	}
	state.mutex.Lock()
	state.usage = contextUsage{}
	state.mutex.Unlock()
	agent.emit(state.id, harness.Event{Kind: harness.EventCompacted})
	return nil
}

func previousSummary(history []chatMessage) (string, int) {
	if len(history) == 0 || history[0].Role != roleUser {
		return "", 0
	}
	text := history[0].text()
	if !strings.HasPrefix(text, summaryOpening) {
		return "", 0
	}
	body := strings.TrimSpace(strings.TrimPrefix(text, summaryOpening))
	body = strings.TrimPrefix(body, "<summary>")
	body = strings.TrimSuffix(body, "</summary>")
	return strings.TrimSpace(body), 1
}

func summaryMessage(summary string) chatMessage {
	return chatMessage{Role: roleUser, Content: textContent(summaryOpening + "\n\n<summary>\n" + summary + "\n</summary>")}
}

func cutPoint(history []chatMessage, start int) int {
	total := 0
	index := len(history)
	for index > start && total < keepRecentTokens {
		index--
		total += estimateTokens(history[index : index+1])
	}
	for index < len(history) && history[index].Role == roleTool {
		index++
	}
	return index
}

func summarize(ctx context.Context, model turnModel, messages []chatMessage, previous string) (string, error) {
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "<conversation>\n%s\n</conversation>\n\n", serializeConversation(messages))
	if previous != "" {
		fmt.Fprintf(&prompt, "<previous-summary>\n%s\n</previous-summary>\n\n", previous)
		prompt.WriteString(updateSummarizationPrompt)
	} else {
		prompt.WriteString(summarizationPrompt)
	}
	request := chatRequest{
		Model:    model.model.ModelID,
		Messages: []chatMessage{systemMessage(summarizationSystemPrompt), {Role: roleUser, Content: textContent(prompt.String())}},
	}
	result, err := model.client.stream(ctx, request, streamHandlers{})
	if err != nil {
		return "", err
	}
	if result.finishReason == finishLength {
		return "", fmt.Errorf("the summary was cut off by the output limit")
	}
	summary := strings.TrimSpace(result.message.text())
	if summary == "" {
		return "", fmt.Errorf("the model returned an empty summary")
	}
	return summary, nil
}

func serializeConversation(messages []chatMessage) string {
	parts := make([]string, 0, len(messages))
	for _, message := range messages {
		switch message.Role {
		case roleUser:
			parts = append(parts, "[User]: "+message.text())
		case roleAssistant:
			if text := strings.TrimSpace(message.text()); text != "" {
				parts = append(parts, "[Assistant]: "+text)
			}
			if len(message.ToolCalls) > 0 {
				parts = append(parts, "[Assistant tool calls]: "+describeCalls(message.ToolCalls))
			}
		case roleTool:
			parts = append(parts, "[Tool result]: "+clip(message.text(), toolResultLimit))
		}
	}
	return strings.Join(parts, "\n\n")
}

func describeCalls(calls []toolCall) string {
	described := make([]string, 0, len(calls))
	for _, call := range calls {
		described = append(described, fmt.Sprintf("%s(%s)", call.Function.Name, call.Function.Arguments))
	}
	return strings.Join(described, "; ")
}

func clip(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	kept := strings.ToValidUTF8(text[:limit], "")
	return fmt.Sprintf("%s\n\n[... %d more characters truncated]", kept, len(text)-len(kept))
}

func estimateTokens(messages []chatMessage) int {
	characters := 0
	for _, message := range messages {
		characters += len(message.text()) + len(message.reasoning())
		characters += strings.Count(string(message.Content), `"image_url"`) * imageCharacters
		for _, call := range message.ToolCalls {
			characters += len(call.Function.Name) + len(call.Function.Arguments)
		}
	}
	return (characters + 3) / 4
}

func fileLists(messages []chatMessage) string {
	read, modified := map[string]bool{}, map[string]bool{}
	for _, message := range messages {
		for _, call := range message.ToolCalls {
			target := machinetools.PathOf(json.RawMessage(call.Function.Arguments))
			switch {
			case target == "":
			case call.Function.Name == machinetools.Read:
				read[target] = true
			case call.Function.Name == machinetools.Edit || call.Function.Name == machinetools.Write:
				modified[target] = true
			}
		}
	}
	for target := range modified {
		delete(read, target)
	}
	return fileSection("read-files", read) + fileSection("modified-files", modified)
}

func fileSection(tag string, files map[string]bool) string {
	if len(files) == 0 {
		return ""
	}
	sorted := make([]string, 0, len(files))
	for target := range files {
		sorted = append(sorted, target)
	}
	sort.Strings(sorted)
	return fmt.Sprintf("\n\n<%s>\n%s\n</%s>", tag, strings.Join(sorted, "\n"), tag)
}
