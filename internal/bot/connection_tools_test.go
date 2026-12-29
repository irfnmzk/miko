package bot

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/connection"
	"github.com/irfnmzk/miko/internal/connection/fakemcp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type connectionFixture struct {
	fixture
	connections *connection.Service
}

func newConnectionFixture(t *testing.T) connectionFixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	fake := &fakeHarness{}
	sessions := session.NewService(session.Options{Store: database, Harnesses: []harness.Harness{fake}, Publisher: nopPublisher{}})
	fake.listener = sessions.HandleHarnessEvent
	var bots *Service
	connections := connection.NewService(connection.Options{
		Store: database, Sessions: sessions, Publisher: nopPublisher{}, Sealer: secret.ForHome(directory), AllowLocal: true,
		BotChanged: func(ctx context.Context, botID string, chatSessionID string) {
			bots.ConnectionsChanged(ctx, botID, chatSessionID)
		},
	})
	t.Cleanup(connections.Close)
	bots = NewService(Options{Store: database, Sessions: sessions, Publisher: nopPublisher{}, Root: filepath.Join(directory, "bots"), ToolsURL: "http://127.0.0.1:7420/mcp", Connections: connections})
	sessions.SetHooks(bots)
	sessions.SetTurnListener(bots.OnTurnFinished)
	sessions.SetToolCallRunner(bots.RunApprovedToolCall)
	return connectionFixture{fixture: fixture{bots: bots, sessions: sessions, harness: fake, store: database}, connections: connections}
}

func callText(t *testing.T, test connectionFixture, botID string, name string, arguments map[string]any) (string, error) {
	t.Helper()
	result, err := callTool(t, test.fixture, botID, name, arguments)
	return result.Text, err
}

func waitForPrompt(t *testing.T, test connectionFixture, text string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		test.harness.mutex.Lock()
		for _, prompt := range test.harness.prompts {
			if strings.Contains(prompt, text) {
				test.harness.mutex.Unlock()
				return
			}
		}
		test.harness.mutex.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no prompt contained %q", text)
}

func TestAProposedServerShowsACardAndConnectingGrantsItOnlyToTheProposer(t *testing.T) {
	test := newConnectionFixture(t)
	server := fakemcp.New(t, fakemcp.Open)
	ada := createBot(t, test.fixture)
	rex := createBot(t, test.fixture)

	reply, err := callText(t, test, ada.ID, "propose_connection", map[string]any{"url": server.URL, "service": "Fake", "reason": "to echo things", "found_at": "the user"})
	if err != nil || !strings.Contains(reply, "End your turn") {
		t.Fatalf("propose = %q, %v", reply, err)
	}
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemConnection)
	if card.Connection.Title != "Fake" || card.Connection.Kind != api.ConnectionCardConnect || card.Connection.Reason != "to echo things" {
		t.Fatalf("card = %+v", card.Connection)
	}
	response, err := test.connections.ConnectProposal(context.Background(), card.Connection.ProposalID, api.ConnectRequest{Origin: "http://127.0.0.1:7420"})
	if err != nil || response.Connection == nil {
		t.Fatalf("connect = %+v, %v", response, err)
	}
	waitForPrompt(t, test, "The user connected Fake")

	adaFound, _ := callText(t, test, ada.ID, "find_tools", map[string]any{"query": "echo"})
	rexFound, _ := callText(t, test, rex.ID, "find_tools", map[string]any{"query": "echo"})
	if !strings.Contains(adaFound, "fake__echo") || strings.Contains(rexFound, "fake__echo") {
		t.Fatalf("ada found:\n%s\nrex found:\n%s", adaFound, rexFound)
	}
	settled := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemConnection)
	if settled.Connection.State != api.ConnectionCardConnected {
		t.Fatalf("card state = %s", settled.Connection.State)
	}
}

func TestAnotherBotAsksForAccessAndAllowingGrantsIt(t *testing.T) {
	test := newConnectionFixture(t)
	server := fakemcp.New(t, fakemcp.Open)
	ada := createBot(t, test.fixture)
	rex := createBot(t, test.fixture)
	added, err := test.connections.Add(context.Background(), api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	test.connections.Grant(context.Background(), added.Connection.ID, ada.ID)

	callText(t, test, rex.ID, "propose_connection", map[string]any{"url": server.URL, "service": "Fake", "reason": "to file the bug"})
	card := lastItemOfKind(t, test.fixture, rex.SessionID, api.ItemConnection)
	if card.Connection.Kind != api.ConnectionCardAccess {
		t.Fatalf("expected an access card, got %+v", card.Connection)
	}
	if err := test.connections.AllowProposal(context.Background(), card.Connection.ProposalID); err != nil {
		t.Fatalf("allow: %v", err)
	}

	found, _ := callText(t, test, rex.ID, "find_tools", map[string]any{"query": "echo"})
	if !strings.Contains(found, "fake__echo") {
		t.Fatalf("rex did not get the tools:\n%s", found)
	}
	waitForPrompt(t, test, "The user let you use Fake")
}

func TestAnAskToolWaitsForApprovalThenMikoRunsItAndTellsTheBot(t *testing.T) {
	test := newConnectionFixture(t)
	server := fakemcp.New(t, fakemcp.Open)
	ada := createBot(t, test.fixture)
	added, _ := test.connections.Add(context.Background(), api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})
	test.connections.Grant(context.Background(), added.Connection.ID, ada.ID)

	reply, err := callText(t, test, ada.ID, "use_tool", map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "hello"}})
	if err != nil || !strings.Contains(reply, "End your turn") || len(server.Calls()) != 0 {
		t.Fatalf("use_tool = %q, %v, calls %v", reply, err, server.Calls())
	}
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)
	if card.Card.Tool != "fake__send_message" || !strings.Contains(card.Card.Arguments, `"text": "hello"`) {
		t.Fatalf("approval card = %+v", card.Card)
	}
	if _, err := test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "allow"); err != nil {
		t.Fatalf("answer: %v", err)
	}

	waitForPrompt(t, test, "send_message: hello")
	if calls := server.Calls(); len(calls) != 1 || calls[0] != "send_message" {
		t.Fatalf("server calls = %v", calls)
	}
}

func connectedAskTool(t *testing.T, test connectionFixture) (*fakemcp.Server, api.Bot, string) {
	t.Helper()
	server := fakemcp.New(t, fakemcp.Open)
	ada := createBot(t, test.fixture)
	added, err := test.connections.Add(context.Background(), api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	test.connections.Grant(context.Background(), added.Connection.ID, ada.ID)
	return server, ada, added.Connection.ID
}

func (test connectionFixture) ruleOf(t *testing.T, connectionID string, name string) api.ToolRule {
	t.Helper()
	details, err := test.connections.Details(context.Background(), connectionID)
	if err != nil {
		t.Fatalf("details: %v", err)
	}
	for _, tool := range details.Tools {
		if tool.Name == name {
			return tool.Rule
		}
	}
	t.Fatalf("no tool %s", name)
	return ""
}

func TestAnAlwaysAllowedToolRunsWithoutAskingAgain(t *testing.T) {
	test := newConnectionFixture(t)
	server, ada, connectionID := connectedAskTool(t, test)
	callText(t, test, ada.ID, "use_tool", map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "first"}})
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)

	settled, err := test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "always_allow")
	if err != nil || !card.Card.CanAlwaysAllow || settled.ID != card.ID {
		t.Fatalf("answer = %+v, %v on %+v", settled, err, card.Card)
	}
	waitForPrompt(t, test, "send_message: first")
	waitIdle(t, test.fixture, ada.SessionID)
	reply, err := callText(t, test, ada.ID, "use_tool", map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "second"}})

	if err != nil || reply != "send_message: second" || len(server.Calls()) != 2 {
		t.Fatalf("expected the second call to run at once, got %q, %v, calls %v", reply, err, server.Calls())
	}
	if last := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval); last.ID != card.ID || !last.Card.AlwaysAllowed {
		t.Fatalf("expected no second card, got %+v", last.Card)
	}
	if rule := test.ruleOf(t, connectionID, "send_message"); rule != api.ToolAllow {
		t.Fatalf("rule = %s", rule)
	}
}

func TestADeniedToolDoesNotRunAndAsksAgainOnTheNextCall(t *testing.T) {
	test := newConnectionFixture(t)
	server, ada, connectionID := connectedAskTool(t, test)
	send := map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "hello"}}
	callText(t, test, ada.ID, "use_tool", send)
	denied := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)

	if _, err := test.sessions.AnswerCard(context.Background(), ada.SessionID, denied.ID, "deny"); err != nil {
		t.Fatalf("answer: %v", err)
	}
	waitForPrompt(t, test, "the user is asked again")
	waitIdle(t, test.fixture, ada.SessionID)
	callText(t, test, ada.ID, "use_tool", send)

	second := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)
	if second.ID == denied.ID || second.Card.State != api.CardPending || len(server.Calls()) != 0 {
		t.Fatalf("expected a new card and no call, got %+v, calls %v", second.Card, server.Calls())
	}
	if rule := test.ruleOf(t, connectionID, "send_message"); rule != api.ToolAsk {
		t.Fatalf("rule = %s", rule)
	}
}

func TestAPlainAllowRunsTheToolOnceAndKeepsAsking(t *testing.T) {
	test := newConnectionFixture(t)
	_, ada, connectionID := connectedAskTool(t, test)
	callText(t, test, ada.ID, "use_tool", map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "once"}})
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)

	test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "allow")
	waitForPrompt(t, test, "send_message: once")

	if rule := test.ruleOf(t, connectionID, "send_message"); rule != api.ToolAsk {
		t.Fatalf("rule = %s", rule)
	}
}

func TestAlwaysAllowDoesNotUnblockAToolBlockedSince(t *testing.T) {
	test := newConnectionFixture(t)
	server, ada, connectionID := connectedAskTool(t, test)
	callText(t, test, ada.ID, "use_tool", map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "hello"}})
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)
	test.connections.SetToolRule(context.Background(), connectionID, "send_message", api.ToolBlock)

	test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "always_allow")
	waitForPrompt(t, test, "the user blocked this tool since")

	if rule := test.ruleOf(t, connectionID, "send_message"); rule != api.ToolBlock || len(server.Calls()) != 0 {
		t.Fatalf("rule = %s, calls %v", rule, server.Calls())
	}
}

func TestAGuestsTurnOffersOnlyAOneTimeAllow(t *testing.T) {
	test := newConnectionFixture(t)
	server, ada, connectionID := connectedAskTool(t, test)
	outcomes := duringTurn(test.fixture, "greet Ana", func() toolOutcome {
		_, err := callText(t, test, ada.ID, "use_tool", map[string]any{"name": "fake__send_message", "arguments": map[string]string{"text": "hi Ana"}})
		return toolOutcome{err: err}
	})
	guest := member.WithCurrent(context.Background(), store.Member{ID: "rina", Name: "Rina"})

	if _, err := test.sessions.SendMessage(guest, ada.SessionID, api.SendMessageRequest{Text: "greet Ana"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	card := waitForPendingApproval(t, test.fixture, ada.SessionID)
	_, refused := test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "always_allow")
	_, err := test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "allow")
	outcome := <-outcomes
	waitIdle(t, test.fixture, ada.SessionID)

	if card.Card.CanAlwaysAllow || refused == nil || err != nil || outcome.err != nil {
		t.Fatalf("expected only a one-time allow, got %+v, %v, %v, %v", card.Card, refused, err, outcome.err)
	}
	if rule := test.ruleOf(t, connectionID, "send_message"); rule != api.ToolAsk || len(server.Calls()) != 1 {
		t.Fatalf("rule = %s, calls %v", rule, server.Calls())
	}
}

func TestAnOrdinaryApprovalCannotBeAlwaysAllowed(t *testing.T) {
	test := newConnectionFixture(t)
	ada := createBot(t, test.fixture)
	callText(t, test, ada.ID, "request_approval", map[string]any{"action": "Send invoice INV-12"})
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemApproval)

	_, err := test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "always_allow")

	if err == nil || card.Card.CanAlwaysAllow {
		t.Fatalf("expected a refusal, got %v on %+v", err, card.Card)
	}
}

func TestASignInLinkBecomesACardAndDoneWakesTheBot(t *testing.T) {
	test := newConnectionFixture(t)
	ada := createBot(t, test.fixture)

	reply, err := callText(t, test, ada.ID, "request_sign_in", map[string]any{"url": "https://backend.example.com/connect/abc", "service": "Gmail", "reason": "to read unread mail"})
	if err != nil || !strings.Contains(reply, "End your turn") {
		t.Fatalf("request_sign_in = %q, %v", reply, err)
	}
	card := lastItemOfKind(t, test.fixture, ada.SessionID, api.ItemSignIn)
	if card.Text != "Please sign in to Gmail to read unread mail" || card.Card.SignIn.Domain != "backend.example.com" {
		t.Fatalf("card = %+v %+v", card, card.Card.SignIn)
	}
	if _, err := test.sessions.AnswerCard(context.Background(), ada.SessionID, card.ID, "done"); err != nil {
		t.Fatalf("answer: %v", err)
	}

	waitForPrompt(t, test, "The user says they finished: Please sign in to Gmail")
}

func TestASignInLinkMustBeHTTPS(t *testing.T) {
	test := newConnectionFixture(t)
	ada := createBot(t, test.fixture)

	_, err := callText(t, test, ada.ID, "request_sign_in", map[string]any{"url": "javascript:alert(1)", "service": "Gmail"})

	if err == nil {
		t.Fatal("expected a refusal")
	}
}

func TestANewSessionTellsTheBotWhichConnectionsItHas(t *testing.T) {
	test := newConnectionFixture(t)
	server := fakemcp.New(t, fakemcp.Open)
	ada := createBot(t, test.fixture)
	added, _ := test.connections.Add(context.Background(), api.ConnectRequest{URL: server.URL, Origin: "http://127.0.0.1:7420"})
	test.connections.Grant(context.Background(), added.Connection.ID, ada.ID)
	startNewSession(test.fixture, ada.ID)

	test.sessions.SendMessage(context.Background(), ada.SessionID, api.SendMessageRequest{Text: "hi"})
	waitIdle(t, test.fixture, ada.SessionID)

	if prompt := test.harness.lastPrompt(); !strings.Contains(prompt, "- fake (Fake, 127.0.0.1): 2 tools") {
		t.Fatalf("prompt does not list the connection:\n%s", prompt)
	}
}
