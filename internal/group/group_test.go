package group

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestAMentionStartsOnlyThatBot(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)

	test.send(t, group, "@writer please summarize")
	test.waitIdle(t, writer, researcher)

	if len(test.promptsOf(t, writer)) != 1 || len(test.promptsOf(t, researcher)) != 0 {
		t.Fatalf("expected only the writer to run, got %d and %d", len(test.promptsOf(t, writer)), len(test.promptsOf(t, researcher)))
	}
}

func TestEveryoneStartsEveryMember(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)

	test.send(t, group, "@everyone status?")
	test.waitIdle(t, writer, researcher)

	if len(test.promptsOf(t, writer)) != 1 || len(test.promptsOf(t, researcher)) != 1 {
		t.Fatal("expected both bots to run")
	}
}

func TestAMessageWithNoMentionStartsNoTurn(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)

	test.send(t, group, "hello")
	test.waitIdle(t, writer, researcher)

	if len(test.promptsOf(t, writer)) != 0 || len(test.promptsOf(t, researcher)) != 0 {
		t.Fatalf("expected no turns, got %d and %d", len(test.promptsOf(t, writer)), len(test.promptsOf(t, researcher)))
	}
}

func TestAWokenBotGetsTheMessageThatWokeItAndReadsTheRestItself(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.send(t, group, "prices went up in March")

	test.send(t, group, "@writer sum it up")
	test.waitIdle(t, writer, researcher)

	prompts := test.promptsOf(t, writer)
	if len(prompts) != 1 || !strings.Contains(prompts[0], "@writer sum it up") || !strings.Contains(prompts[0], "read_chat") {
		t.Fatalf("expected the waking message and a pointer to read_chat, got %v", prompts)
	}
	if strings.Contains(prompts[0], "prices went up in March") {
		t.Fatalf("expected no copied conversation:\n%s", prompts[0])
	}
}

func TestABotReplyWithNoMentionWakesNobody(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.groups.setActive(writer.ID, &activeDelivery{delivery: delivery{groupID: group.ID, reason: reasonMention}})

	reply, err := test.groups.SendToChat(context.Background(), writer.ID, group.ID, "Here is the summary.", nil)
	test.waitIdle(t, researcher)

	if err != nil || strings.Contains(reply, "Woke") || len(test.promptsOf(t, researcher)) != 0 {
		t.Fatalf("expected nobody woken, got %q, %v", reply, err)
	}
}

func TestTheBotsOwnReplyStaysInItsChatAndIsNotPostedToTheGroup(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.reply = func(string) string { return "Done: summary.md" }

	test.send(t, group, "@writer summarize")
	test.waitIdle(t, writer)

	if posts := botPosts(test.groupMessages(t, group)); len(posts) != 0 {
		t.Fatalf("expected nothing posted for the bot, got %v", posts)
	}
	writerItems, _ := test.store.Items(context.Background(), writer.SessionID)
	if writerItems[0].Kind != store.ItemOrigin || !strings.Contains(writerItems[0].Text, "summarize") {
		t.Fatalf("expected an origin line in the writer's chat, got %s %q", writerItems[0].Kind, writerItems[0].Text)
	}
	last := writerItems[len(writerItems)-1]
	if last.Kind != store.ItemMessage || last.Text != "Done: summary.md" {
		t.Fatalf("expected the reply left as written, got %s %q", last.Kind, last.Text)
	}
}

func TestWhatTheBotPostsWithSendToChatIsPostedOnce(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.onPrompt = func(harnessSessionID string, prompt string) {
		test.groups.SendToChat(context.Background(), test.botOfHarnessSession(t, harnessSessionID), "launch", "On it.", nil)
	}
	test.harness.reply = func(string) string { return "private notes" }

	test.send(t, group, "@writer go")
	test.waitIdle(t, writer)

	posts := botPosts(test.groupMessages(t, group))
	if len(posts) != 1 || posts[0].Text != "On it." {
		t.Fatalf("expected only the posted line, got %v", posts)
	}
}

func TestABusyBotGetsGroupMessagesAfterItsTurn(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.gate = make(chan struct{})
	test.send(t, group, "@writer first")
	waitFor(t, func() bool { return test.harness.promptCount() == 1 })

	test.send(t, group, "@writer second")
	if test.groups.queued(writer.ID) != 1 {
		t.Fatalf("expected the second message queued, got %d", test.groups.queued(writer.ID))
	}
	close(test.harness.gate)
	test.waitIdle(t, writer)

	prompts := test.promptsOf(t, writer)
	if len(prompts) != 2 || !strings.Contains(prompts[1], "second") {
		t.Fatalf("expected the second message in a later turn, got %d prompts", len(prompts))
	}
}

func TestABotMentioningAnotherBotWakesIt(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.onPrompt = func(harnessSessionID string, prompt string) {
		if test.botOfHarnessSession(t, harnessSessionID) == researcher.ID {
			test.groups.SendToChat(context.Background(), researcher.ID, group.ID, "@Writer please write the summary", nil)
		}
	}

	test.send(t, group, "@researcher compare pricing")
	test.waitIdle(t, writer, researcher)

	prompts := test.promptsOf(t, writer)
	if len(prompts) != 1 || !strings.Contains(prompts[0], "Researcher mentioned you: @Writer please write the summary") {
		t.Fatalf("expected the writer woken by the mention, got %v", prompts)
	}
}

func TestABotCanWakeSeveralBotsButNotEveryone(t *testing.T) {
	test := newFixture(t)
	writer, researcher, designer := test.addBot(t, "Writer"), test.addBot(t, "Researcher"), test.addBot(t, "Designer")
	group := test.addGroup(t, writer, researcher, designer)
	test.groups.setActive(writer.ID, &activeDelivery{delivery: delivery{groupID: group.ID, reason: reasonMention}})

	everyone, _ := test.groups.SendToChat(context.Background(), writer.ID, group.ID, "@everyone hello", nil)
	both, _ := test.groups.SendToChat(context.Background(), writer.ID, group.ID, "@Researcher and @Designer, over to you. @Writer", nil)
	test.waitIdle(t, researcher, designer)

	if strings.Contains(everyone, "Woke") {
		t.Fatalf("a bot must not wake everyone, got %q", everyone)
	}
	if !strings.Contains(both, "Woke Researcher, Designer") || len(test.promptsOf(t, writer)) != 0 {
		t.Fatalf("expected both others woken and not the sender, got %q", both)
	}
}

func TestBotsCanKeepWakingEachOtherWithoutALimit(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.send(t, group, "@writer go")
	test.waitIdle(t, writer)
	for index := 0; index < 20; index++ {
		test.sessions.PostBotMessage(context.Background(), group.SessionID, writer.ID, "@Researcher next", nil)
	}
	test.groups.setActive(writer.ID, &activeDelivery{delivery: delivery{groupID: group.ID, reason: reasonMention}})

	reply, err := test.groups.SendToChat(context.Background(), writer.ID, group.ID, "@Researcher one more", nil)

	if err != nil || !strings.Contains(reply, "Woke Researcher") {
		t.Fatalf("expected the researcher woken, got %q, %v", reply, err)
	}
}

func TestReadChatRefusesAGroupTheBotIsNotIn(t *testing.T) {
	test := newFixture(t)
	writer, researcher, designer := test.addBot(t, "Writer"), test.addBot(t, "Researcher"), test.addBot(t, "Designer")
	test.addGroup(t, writer, researcher)

	_, err := test.groups.ReadChat(context.Background(), designer.ID, "launch", "", "")

	if err == nil {
		t.Fatal("expected a refusal for a bot outside the group")
	}
}

func TestAGroupOfTheMakerAndOneBotIsRefused(t *testing.T) {
	test := newFixture(t)
	writer := test.addBot(t, "Writer")

	_, err := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "solo", BotIDs: []string{writer.ID}})

	if err == nil || !strings.Contains(err.Error(), "use its own chat") {
		t.Fatalf("expected a group of the maker and one bot to be refused, got %v", err)
	}
}

func botPosts(items []store.Item) []store.Item {
	posts := []store.Item{}
	for _, item := range items {
		if item.Kind == store.ItemMessage && item.Role == store.RoleAssistant {
			posts = append(posts, item)
		}
	}
	return posts
}

func TestAGroupReportsItsLastMessageForTheChatList(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.onPrompt = func(harnessSessionID string, prompt string) {
		test.groups.SendToChat(context.Background(), test.botOfHarnessSession(t, harnessSessionID), "launch", "Here you go", nil)
	}
	test.send(t, group, "@writer summary please")
	test.waitIdle(t, writer)

	groups, _ := test.groups.List(test.ctx)

	if groups[0].LastMessage != "Here you go" || groups[0].LastSpeakerID != writer.ID || groups[0].LastMessageAt == "" {
		t.Fatalf("expected the writer's reply as the last message, got %+v", groups[0])
	}
}
