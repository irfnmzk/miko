package group

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	recapMessages      = 10
	recapBytes         = 4 << 10
	packetMessages     = 20
	packetBytes        = 8 << 10
	jobSummaryLength   = 120
	computerGroupsRoot = "/home/miko/groups"
)

func (service *Service) ForgetDelivered(ctx context.Context, botID string) {
	service.options.Store.ResetGroupCursors(ctx, botID)
}

func (service *Service) Context(ctx context.Context, botID string) string {
	current, found := service.activeOf(botID)
	if !found {
		return ""
	}
	record, err := service.options.Store.Group(ctx, current.groupID)
	if err != nil {
		return ""
	}
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return ""
	}
	cursor, _ := service.options.Store.GroupCursor(ctx, record.ID, botID)
	unseen := conversation(itemsAfter(items, cursor))
	if len(items) > 0 {
		service.options.Store.SetGroupCursor(ctx, record.ID, botID, items[len(items)-1].ID)
	}
	section, shown := service.unseenSection(ctx, unseen)
	service.markActive(botID, record.ID, func(active *activeDelivery) { active.shown = shown })
	var builder strings.Builder
	fmt.Fprintf(&builder, "<miko_chat id=%q name=%q kind=\"group\">\n", record.ID, record.Name)
	builder.WriteString("Members:\n" + service.memberLines(ctx, record, botID))
	builder.WriteString(section)
	builder.WriteString(service.taskLine(ctx, current, botID))
	builder.WriteString(groupRules(record.ID))
	builder.WriteString("</miko_chat>\n\n")
	return builder.String()
}

func itemsAfter(items []store.Item, cursor string) []store.Item {
	if cursor == "" {
		return items
	}
	for index, item := range items {
		if item.ID == cursor {
			return items[index+1:]
		}
	}
	return items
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

func (service *Service) unseenSection(ctx context.Context, unseen []store.Item) (string, []string) {
	lines := []string{}
	shown := []string{}
	used := 0
	for index := len(unseen) - 1; index >= 0 && len(lines) < packetMessages; index-- {
		line := service.chatLine(ctx, unseen[index])
		if used+len(line) > packetBytes && len(lines) > 0 {
			break
		}
		used += len(line)
		lines = append(lines, line)
		shown = append(shown, unseen[index].ID)
	}
	if len(lines) == 0 {
		return "No new messages since you last looked.\n", shown
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "New since you last looked (%d):\n", len(lines))
	if earlier := len(unseen) - len(lines); earlier > 0 {
		fmt.Fprintf(&builder, "(+%d earlier; read them with read_chat)\n", earlier)
	}
	for index := len(lines) - 1; index >= 0; index-- {
		builder.WriteString(lines[index])
	}
	return builder.String(), shown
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
		return fmt.Sprintf("\n%s mentioned you in the group: %s\nAnswer it in the group.\n", service.botName(ctx, current.fromBotID), current.request)
	}
	return "\n" + service.personName(ctx, current.startedBy) + " " + personTask(current.reason) + "\n" + service.guestNote(ctx, current.startedBy, botID)
}

func personTask(reason reason) string {
	switch reason {
	case reasonFollowUp:
		return "wrote to the group without naming anyone; you spoke last, so they are continuing with you. Answer it."
	case reasonFirst:
		return "wrote to the group without naming anyone and no bot has spoken yet; you are listed first, so answer it."
	case reasonEveryone:
		return "addressed every member with @everyone. Answer from your own job."
	}
	return "addressed you in the group. Answer it."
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

func groupRules(groupID string) string {
	return fmt.Sprintf(`
How to work in a group:
- Post in the group with send_to_chat. When the work takes more than a moment, first post one short line (for example "On it: comparing the pricing"), work quietly, then post the result. No step-by-step narration.
- If you end the turn without posting to this group, your final reply is posted for you.
- To ask another member to do something, mention them with @ and their name in your message (several are fine); they wake up and answer in the group. Write a name without @ when you only talk about them. Only people can wake @everyone.
- Long output (tables, reports, code) goes in a file; post a short summary and the file path. The group's shared folder is %s/%s/ (create it if missing).
- Read older messages with read_chat.
- Do not repeat things from your private chat with the user unless they ask.
`, computerGroupsRoot, groupID)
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

func (service *Service) Recap(ctx context.Context, botID string) string {
	var builder strings.Builder
	for _, record := range service.GroupsOf(ctx, botID) {
		lines := service.recentLines(ctx, record)
		if lines == "" {
			continue
		}
		fmt.Fprintf(&builder, "In %s (id %s):\n%s", record.Name, record.ID, lines)
	}
	return builder.String()
}

func (service *Service) recentLines(ctx context.Context, record store.Group) string {
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return ""
	}
	messages := conversation(items)
	lines := []string{}
	used := 0
	for index := len(messages) - 1; index >= 0 && len(lines) < recapMessages; index-- {
		line := service.chatLine(ctx, messages[index])
		if used+len(line) > recapBytes && len(lines) > 0 {
			break
		}
		used += len(line)
		lines = append(lines, line)
	}
	var builder strings.Builder
	for index := len(lines) - 1; index >= 0; index-- {
		builder.WriteString(lines[index])
	}
	return builder.String()
}
