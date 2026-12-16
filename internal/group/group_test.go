package group

import (
	"context"
	"fmt"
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

func TestABotTaggedAfterUntaggedMessagesSeesThemInItsCatchUp(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.send(t, group, "prices went up in March")
	test.send(t, group, "yearly plans too")

	test.send(t, group, "@writer sum it up")
	test.waitIdle(t, writer, researcher)

	prompts := test.promptsOf(t, writer)
	if len(prompts) != 1 || !strings.Contains(prompts[0], "prices went up in March") || !strings.Contains(prompts[0], "yearly plans too") {
		t.Fatalf("expected the untagged messages in the catch-up, got %v", prompts)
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

func TestTheFinalReplyIsPostedWhenTheBotDidNotPost(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.reply = func(string) string { return "Done: summary.md" }

	test.send(t, group, "@writer summarize")
	test.waitIdle(t, writer)

	posts := botPosts(test.groupMessages(t, group))
	if len(posts) != 1 || posts[0].Text != "Done: summary.md" || decodeMessage(posts[0]).BotID != writer.ID {
		t.Fatalf("expected the writer's final reply posted, got %v", posts)
	}
	writerItems, _ := test.store.Items(context.Background(), writer.SessionID)
	if writerItems[0].Kind != store.ItemOrigin || !strings.Contains(writerItems[0].Text, "summarize") {
		t.Fatalf("expected an origin line in the writer's chat, got %s %q", writerItems[0].Kind, writerItems[0].Text)
	}
}

func TestAReplyPostedToTheGroupIsNotRepeatedInTheBotsOwnChat(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.reply = func(string) string { return "Hello!" }

	test.send(t, group, "@writer hello")
	test.waitIdle(t, writer)

	writerItems, _ := test.store.Items(context.Background(), writer.SessionID)
	for _, item := range writerItems {
		if item.Kind == store.ItemMessage && item.Text == "Hello!" {
			t.Fatal("the reply should live in the group only")
		}
	}
	last := writerItems[len(writerItems)-1]
	if last.Kind != store.ItemNotice || last.Text != "Replied in launch." {
		t.Fatalf("expected a pointer to the group, got %s %q", last.Kind, last.Text)
	}
}

func TestABotThatPostsItselfIsNotPostedTwice(t *testing.T) {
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
	writerItems, _ := test.store.Items(context.Background(), writer.SessionID)
	last := writerItems[len(writerItems)-1]
	if last.Kind != store.ItemNotice || last.Text != "Replied in launch." {
		t.Fatalf("expected the closing words replaced by a pointer, got %s %q", last.Kind, last.Text)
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

func TestTheCatchUpHoldsOnlyMessagesAfterTheCursor(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.send(t, group, "@writer first request")
	test.waitIdle(t, writer, researcher)

	test.send(t, group, "@writer second request")
	test.waitIdle(t, writer, researcher)

	second := test.promptsOf(t, writer)[1]
	if strings.Contains(second, "first request") || !strings.Contains(second, "second request") {
		t.Fatalf("expected only new messages in the catch-up:\n%s", second)
	}
}

func TestTheCatchUpIsCappedAtTwentyMessages(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	for index := 0; index < 25; index++ {
		test.sessions.AddUserMessage(context.Background(), group.SessionID, api.SendMessageRequest{Text: fmt.Sprintf("note %02d", index)})
	}

	test.send(t, group, "@writer go")
	test.waitIdle(t, writer)

	prompt := test.promptsOf(t, writer)[0]
	if !strings.Contains(prompt, "(+6 earlier") || strings.Contains(prompt, "note 05") || !strings.Contains(prompt, "note 24") {
		t.Fatalf("expected the last 20 messages and a count of older ones:\n%s", prompt)
	}
}

func TestAfterAFreshSessionTheCatchUpRepeatsRecentMessages(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.send(t, group, "@writer first request")
	test.waitIdle(t, writer)

	test.groups.ForgetDelivered(context.Background(), writer.ID)
	test.send(t, group, "@writer second request")
	test.waitIdle(t, writer)

	second := test.promptsOf(t, writer)[1]
	if !strings.Contains(second, "first request") {
		t.Fatalf("expected the earlier messages again after a fresh session:\n%s", second)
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
	if len(prompts) != 1 || !strings.Contains(prompts[0], "Researcher mentioned you in the group: @Writer please write the summary") {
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

func TestBotWakesStopAtTheLimitUntilTheUserWritesAgain(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.send(t, group, "@writer go")
	test.waitIdle(t, writer)
	for index := 0; index < maxBotWakes; index++ {
		test.sessions.PostBotMessage(context.Background(), group.SessionID, writer.ID, "@Researcher next", nil)
	}
	test.groups.setActive(writer.ID, &activeDelivery{delivery: delivery{groupID: group.ID, reason: reasonMention}})

	reply, err := test.groups.SendToChat(context.Background(), writer.ID, group.ID, "@Researcher one more", nil)

	if err != nil || !strings.Contains(reply, "limit") || strings.Contains(reply, "Woke") {
		t.Fatalf("expected the wake limit, got %q, %v", reply, err)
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

func TestTheRecapHoldsTheBotsRecentGroupExchanges(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.reply = func(string) string { return "Linear is cheaper" }
	test.send(t, group, "@writer compare pricing")
	test.waitIdle(t, writer)

	recap := test.groups.Recap(context.Background(), writer.ID)

	if !strings.Contains(recap, "In launch") || !strings.Contains(recap, "Ada: @writer compare pricing") || !strings.Contains(recap, "Writer: Linear is cheaper") {
		t.Fatalf("expected the exchange in the recap:\n%s", recap)
	}
}

func TestAGroupReportsItsLastMessageForTheChatList(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	test.harness.reply = func(string) string { return "Here you go" }
	test.send(t, group, "@writer summary please")
	test.waitIdle(t, writer)

	groups, _ := test.groups.List(test.ctx)

	if groups[0].LastMessage != "Here you go" || groups[0].LastSpeakerID != writer.ID || groups[0].LastMessageAt == "" {
		t.Fatalf("expected the writer's reply as the last message, got %+v", groups[0])
	}
}
