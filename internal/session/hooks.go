package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	handoffMessages = 30
	handoffBytes    = 16 << 10
)

type Turn struct {
	Session store.Session
	Fresh   bool
	Handoff string
	Trigger string
	Notes   []string
	Origin  Origin
}

type Hooks interface {
	ToolServers(ctx context.Context, record store.Session) []harness.ToolServer
	BeforeTurn(ctx context.Context, record store.Session)
	PreparePrompt(ctx context.Context, turn Turn, prompt harness.Prompt) harness.Prompt
	AfterTurn(ctx context.Context, record store.Session)
	ChatIdle(ctx context.Context, record store.Session)
	ShowPath(ctx context.Context, sessionID string, path string) string
}

type noHooks struct{}

func (noHooks) ToolServers(context.Context, store.Session) []harness.ToolServer { return nil }
func (noHooks) BeforeTurn(context.Context, store.Session)                       {}
func (noHooks) PreparePrompt(_ context.Context, _ Turn, prompt harness.Prompt) harness.Prompt {
	return prompt
}
func (noHooks) AfterTurn(context.Context, store.Session) {}
func (noHooks) ChatIdle(context.Context, store.Session)  {}
func (noHooks) ShowPath(_ context.Context, _ string, path string) string {
	return path
}

func (service *Service) hooks() Hooks {
	if service.options.Hooks == nil {
		return noHooks{}
	}
	return service.options.Hooks
}

func (service *Service) setupFor(ctx context.Context, record store.Session) harness.Setup {
	return harness.Setup{Cwd: record.Cwd, ToolServers: service.hooks().ToolServers(ctx, record), Owner: ownerOf(record)}
}

func ownerOf(record store.Session) string {
	if record.BotID != "" {
		return record.BotID
	}
	return record.ID
}

func (service *Service) handoff(ctx context.Context, sessionID string, skipItemID string) string {
	records, err := service.options.Store.Items(ctx, sessionID)
	if err != nil {
		return ""
	}
	var lines []string
	for index := len(records) - 1; index >= 0 && len(lines) < handoffMessages; index-- {
		record := records[index]
		text := strings.TrimSpace(strings.TrimSpace(record.Text) + "\n" + attachmentNote(record.Payload))
		if record.Kind != store.ItemMessage || record.ID == skipItemID || text == "" {
			continue
		}
		speaker := "User"
		if record.Role == store.RoleAssistant {
			speaker = "You"
		}
		lines = append(lines, speaker+": "+text)
	}
	var builder strings.Builder
	for index := len(lines) - 1; index >= 0; index-- {
		if builder.Len()+len(lines[index]) > handoffBytes {
			builder.Reset()
		}
		builder.WriteString(lines[index])
		builder.WriteString("\n\n")
	}
	return strings.TrimSpace(builder.String())
}
