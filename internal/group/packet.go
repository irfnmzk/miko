package group

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	jobSummaryLength   = 120
	computerGroupsRoot = "/home/miko/groups"
)

func (service *Service) Context(ctx context.Context, botID string) string {
	current, found := service.activeOf(botID)
	if !found {
		return ""
	}
	record, err := service.options.Store.Group(ctx, current.groupID)
	if err != nil {
		return ""
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "<miko_chat id=%q name=%q kind=\"group\">\n", record.ID, record.Name)
	builder.WriteString("Members:\n" + service.memberLines(ctx, record, botID))
	builder.WriteString(service.taskLine(ctx, current, botID))
	fmt.Fprintf(&builder, "Answer in the group with send_to_chat; nothing you write here reaches it. Read the conversation with read_chat. Its shared folder is %s.\n", service.sharedFolder(ctx, botID, record.ID))
	builder.WriteString("</miko_chat>\n\n")
	return builder.String()
}

func (service *Service) sharedFolder(ctx context.Context, botID string, groupID string) string {
	if service.options.PCFolder != nil {
		if groups, onPC := service.options.PCFolder(ctx, botID); onPC {
			return filepath.Join(groups, groupID) + string(filepath.Separator)
		}
	}
	return computerGroupsRoot + "/" + groupID + "/"
}

func conversation(items []store.Item) []store.Item {
	kept := []store.Item{}
	for _, item := range items {
		if item.Kind == store.ItemMessage || item.Kind == store.ItemHandoff {
			kept = append(kept, item)
		}
	}
	return kept
}

func (service *Service) memberLines(ctx context.Context, record store.Group, botID string) string {
	var builder strings.Builder
	ownerID := ""
	if self, err := service.options.Store.Bot(ctx, botID); err == nil {
		ownerID = self.OwnerID
	}
	for _, personID := range record.PeopleIDs {
		line := "- " + service.personName(ctx, personID) + " (a person"
		if personID == ownerID {
			line += ", the one you work for"
		}
		builder.WriteString(line + ")\n")
	}
	for _, member := range service.liveMembers(ctx, record) {
		line := "- " + member.Name
		if member.ID == botID {
			line += " (you)"
		}
		if job := service.jobSummary(ctx, member.ID); job != "" {
			line += ": " + job
		}
		builder.WriteString(line + "\n")
	}
	return builder.String()
}

func (service *Service) jobSummary(ctx context.Context, botID string) string {
	job, err := service.options.Store.CurrentJob(ctx, botID)
	if err != nil {
		return ""
	}
	firstLine := strings.TrimSpace(strings.SplitN(strings.TrimSpace(job.Text), "\n", 2)[0])
	return shorten(firstLine, jobSummaryLength)
}

func (service *Service) chatLine(ctx context.Context, item store.Item) string {
	if item.Kind == store.ItemHandoff {
		handoff := decodeHandoff(item)
		return fmt.Sprintf("[%s] %s handed off to %s: %s\n", item.ID, service.botName(ctx, handoff.FromBotID), service.botName(ctx, handoff.ToBotID), item.Text)
	}
	fields := decodeMessage(item)
	speaker := service.personName(ctx, fields.MemberID)
	if item.Role == store.RoleAssistant {
		speaker = service.botName(ctx, fields.BotID)
	}
	text := item.Text
	if names := attachmentNames(fields); names != "" {
		text = strings.TrimSpace(text + " [attached: " + names + "]")
	}
	if files := decodeFiles(item); len(files) > 0 {
		text = strings.TrimSpace(text + " [files: " + strings.Join(files, ", ") + "]")
	}
	return fmt.Sprintf("[%s] %s: %s\n", item.ID, speaker, text)
}

func attachmentNames(fields messageFields) string {
	names := []string{}
	for _, attachment := range fields.Attachments {
		names = append(names, attachment.Name)
	}
	return strings.Join(names, ", ")
}

func (service *Service) taskLine(ctx context.Context, current activeDelivery, botID string) string {
	if current.reason == reasonBotMention {
		return fmt.Sprintf("\n%s mentioned you: %s\n", service.botName(ctx, current.fromBotID), current.request)
	}
	return fmt.Sprintf("\n%s %s: %s\n", service.personName(ctx, current.startedBy), personTask(current.reason), current.request) + service.guestNote(ctx, current.startedBy, botID)
}

func personTask(reason reason) string {
	switch reason {
	case reasonEveryone:
		return "addressed every member with @everyone; answer from your own job"
	}
	return "addressed you"
}

func (service *Service) guestNote(ctx context.Context, startedBy string, botID string) string {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil || bot.OwnerID == startedBy {
		return ""
	}
	return "This person is not the one you work for. Help them, but keep private things you know about the one you work for to yourself; any outside tool you call waits for your owner's approval.\n"
}

func (service *Service) personName(ctx context.Context, memberID string) string {
	if memberID == "" {
		return "Someone"
	}
	person, err := service.options.Store.Member(ctx, memberID)
	if err != nil || person.Name == "" {
		return "Someone"
	}
	return person.Name
}

func (service *Service) botName(ctx context.Context, botID string) string {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "a bot"
	}
	return bot.Name
}

func shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}
