package session

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	recentAfterSwitch    = 10
	summaryInputBytes    = 120 << 10
	summaryOpening       = "Summary of this chat before it moved to you:"
	recentOpening        = "Latest messages:"
	toolLinePrefix       = "You used a tool: "
	switchSummaryRequest = `This chat is moving to you from another model. Read the conversation below ("You" is you, on the earlier model) and write a checkpoint summary you will use to continue the work. Do not use any tools and do not answer anything in the conversation; only write the summary.

<conversation>
%s
</conversation>

Use this exact format:

## Goal
[What the user is trying to accomplish.]

## Constraints & Preferences
- [Requirements and preferences the user stated, or "(none)".]

## Progress
### Done
- [x] [Completed work]

### In Progress
- [ ] [Current work]

## Key Decisions
- **[Decision]**: [Brief rationale]

## Next Steps
1. [What should happen next]

## Critical Context
- [Data, names, paths and errors needed to continue, or "(none)".]

Keep each section concise. Preserve exact file paths, function names, and error messages.`
)

var errBusySwitching = problem.New("Wait for the answer to finish, then switch.")

func (service *Service) switchHarness(ctx context.Context, record store.Session, harnessID string, request api.SelectionRequest) error {
	if service.isRunning(record.ID) {
		return errBusySwitching
	}
	if err := service.options.Store.SwitchHarness(ctx, record.ID, harnessID, request.Model, encodeOptions(request.ModelOptions)); err != nil {
		return err
	}
	service.addNotice(ctx, record.ID, store.ItemNotice, service.switchNotice(ctx, harnessID, request.Model))
	return nil
}

func (service *Service) switchNotice(ctx context.Context, harnessID string, modelID string) string {
	agent := service.harnessFor(harnessID)
	catalog := agent.Catalog(ctx)
	label := catalog.Name
	for _, model := range catalog.Models {
		if model.ID == modelID {
			label += " · " + model.Name
		}
	}
	return fmt.Sprintf("Switched to %s. It picks up from this chat.", label)
}

func (service *Service) switchHandoff(ctx context.Context, record store.Session, skipItemID string) string {
	items, err := service.options.Store.Items(ctx, record.ID)
	if err != nil {
		return ""
	}
	lines := transcriptLines(items, skipItemID)
	if totalLength(lines) <= handoffBytes {
		return service.handoff(ctx, record.ID, skipItemID)
	}
	older, recent := splitRecent(lines, recentAfterSwitch)
	summary, err := service.askHarness(ctx, record, fmt.Sprintf(switchSummaryRequest, lastBytes(strings.Join(older, "\n\n"), summaryInputBytes)))
	if err != nil || summary == "" {
		log.Printf("summarize chat %s for the new harness: %v", record.ID, err)
		return service.handoff(ctx, record.ID, skipItemID)
	}
	return summaryOpening + "\n\n" + summary + "\n\n" + recentOpening + "\n\n" + strings.Join(recent, "\n\n")
}

func transcriptLines(items []store.Item, skipItemID string) []string {
	var lines []string
	for _, item := range items {
		if item.ID == skipItemID {
			continue
		}
		if line := transcriptLine(item); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func transcriptLine(item store.Item) string {
	switch item.Kind {
	case store.ItemMessage:
		text := strings.TrimSpace(strings.TrimSpace(item.Text) + "\n" + attachmentNote(item.Payload))
		if text == "" {
			return ""
		}
		if item.Role == store.RoleAssistant {
			return "You: " + text
		}
		return "User: " + text
	case store.ItemToolCall:
		if title := decodeToolCall(item.Payload).Title; title != "" {
			return toolLinePrefix + title
		}
	}
	return ""
}

func splitRecent(lines []string, count int) ([]string, []string) {
	messages := 0
	for index := len(lines) - 1; index >= 0; index-- {
		if strings.HasPrefix(lines[index], toolLinePrefix) {
			continue
		}
		messages++
		if messages == count {
			return lines[:index], lines[index:]
		}
	}
	return nil, lines
}

func totalLength(lines []string) int {
	total := 0
	for _, line := range lines {
		total += len(line) + 2
	}
	return total
}

func lastBytes(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return strings.ToValidUTF8(text[len(text)-limit:], "")
}
