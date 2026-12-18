package group

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type fakeHarness struct {
	mutex    sync.Mutex
	listener harness.Listener
	count    int
	prompts  map[string][]string
	reply    func(prompt string) string
	onPrompt func(harnessSessionID string, prompt string)
	gate     chan struct{}
	failWhen func(prompt string) bool
}

func (fake *fakeHarness) ID() string       { return "kiro" }
func (fake *fakeHarness) CostUnit() string { return harness.UnitCredits }
func (fake *fakeHarness) Catalog(context.Context) harness.Catalog {
	return harness.Catalog{ID: "kiro", Name: "Kiro", Available: true}
}
func (fake *fakeHarness) NewSession(context.Context, harness.Setup) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.count++
	return "kiro-" + strings.Repeat("x", fake.count), nil
}
func (fake *fakeHarness) ResumeSession(context.Context, string, harness.Setup) error { return nil }
func (fake *fakeHarness) Configure(context.Context, string, harness.Selection) error { return nil }
func (fake *fakeHarness) RunCommand(context.Context, string, string) error           { return nil }
func (fake *fakeHarness) CanSteer() bool                                             { return false }
func (fake *fakeHarness) Steer(context.Context, string, string) error                { return nil }
func (fake *fakeHarness) TakeBackSteers(context.Context, string) []string            { return nil }
func (fake *fakeHarness) Cancel(string) error                                        { return nil }
func (fake *fakeHarness) Close(context.Context) error                                { return nil }

func (fake *fakeHarness) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	fake.mutex.Lock()
	fake.prompts[harnessSessionID] = append(fake.prompts[harnessSessionID], prompt.Text)
	reply, onPrompt, gate, failWhen := fake.reply, fake.onPrompt, fake.gate, fake.failWhen
	fake.mutex.Unlock()
	if onPrompt != nil {
		onPrompt(harnessSessionID, prompt.Text)
	}
	if gate != nil {
		<-gate
	}
	if failWhen != nil && failWhen(prompt.Text) {
		return harness.StopEndTurn, errors.New("the model failed")
	}
	text := "ok"
	if reply != nil {
		text = reply(prompt.Text)
	}
	if text != "" {
		fake.listener(harness.Event{HarnessSessionID: harnessSessionID, Kind: harness.EventTextDelta, Text: text})
	}
	return harness.StopEndTurn, nil
}

func (fake *fakeHarness) promptCount() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	total := 0
	for _, prompts := range fake.prompts {
		total += len(prompts)
	}
	return total
}

type nopPublisher struct{}

func (nopPublisher) Publish(api.Event) {}

func (nopPublisher) PublishTo(string, api.Event) {}

type contextHooks struct {
	groups *Service
}

func (hooks contextHooks) ToolServers(context.Context, store.Session) []harness.ToolServer {
	return nil
}
func (hooks contextHooks) BeforeTurn(context.Context, store.Session) {}
func (hooks contextHooks) AfterTurn(context.Context, store.Session)  {}
func (hooks contextHooks) ChatIdle(context.Context, store.Session)   {}

func (hooks contextHooks) ShowPath(_ context.Context, _ string, path string) string {
	return path
}
func (hooks contextHooks) PreparePrompt(ctx context.Context, turn session.Turn, prompt harness.Prompt) harness.Prompt {
	if turn.Origin.IsGroup() {
		prompt.Text = hooks.groups.Context(ctx, turn.Session.BotID) + prompt.Text
	}
	return prompt
}

type fixture struct {
	ctx      context.Context
	groups   *Service
	sessions *session.Service
	store    *store.Store
	harness  *fakeHarness
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	return newFixtureWithComputers(t, nil)
}

func newFixtureWithComputers(t *testing.T, machines func(botID string) harness.Machine) fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	fake := &fakeHarness{prompts: map[string][]string{}}
	sessions := session.NewService(session.Options{
		Store: database, Harnesses: []harness.Harness{fake}, Publisher: nopPublisher{},
		BotMachine: machines, AttachmentsRoot: filepath.Join(directory, "attachments"),
	})
	fake.listener = sessions.HandleHarnessEvent
	groups := NewService(Options{Store: database, Sessions: sessions, Publisher: nopPublisher{}, Root: filepath.Join(directory, "groups")})
	sessions.SetHooks(contextHooks{groups: groups})
	sessions.SetTurnListener(groups.OnTurnFinished)
	return fixture{ctx: signedInAs(t, database, "ada"), groups: groups, sessions: sessions, store: database, harness: fake}
}

func signedInAs(t *testing.T, database *store.Store, memberID string) context.Context {
	t.Helper()
	now := time.Now()
	person := store.Member{ID: memberID, Name: strings.ToUpper(memberID[:1]) + memberID[1:], Role: store.RoleOwner, CreatedAt: now, UpdatedAt: now}
	if err := database.CreateMember(context.Background(), person); err != nil {
		t.Fatalf("create member: %v", err)
	}
	return member.WithCurrent(context.Background(), person)
}

func (test fixture) addBot(t *testing.T, name string) store.Bot {
	t.Helper()
	return test.addBotOf(t, "ada", name)
}

func (test fixture) addBotOf(t *testing.T, ownerID string, name string) store.Bot {
	t.Helper()
	ctx := context.Background()
	chat, err := test.sessions.CreateBotChat(ctx, t.TempDir(), name, api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create bot chat: %v", err)
	}
	now := time.Now()
	record := store.Bot{ID: "bot-" + strings.ToLower(strings.ReplaceAll(name, " ", "-")), OwnerID: ownerID, Name: name, SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateBot(ctx, record); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	return record
}

func (test fixture) addGroup(t *testing.T, bots ...store.Bot) api.Group {
	t.Helper()
	ids := []string{}
	for _, bot := range bots {
		ids = append(ids, bot.ID)
	}
	created, err := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: ids})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	return created
}

func (test fixture) send(t *testing.T, group api.Group, text string) {
	t.Helper()
	if _, err := test.groups.SendMessage(test.ctx, group.ID, api.SendMessageRequest{Text: text}); err != nil {
		t.Fatalf("send: %v", err)
	}
}

func (test fixture) waitIdle(t *testing.T, bots ...store.Bot) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		busy := false
		for _, bot := range bots {
			if test.sessions.IsRunning(bot.SessionID) || test.groups.WorkingIn(bot.ID) != "" || test.groups.queued(bot.ID) > 0 {
				busy = true
			}
		}
		if !busy {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("bots did not finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (service *Service) queued(botID string) int {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return len(service.queues[botID])
}

func (test fixture) promptsOf(t *testing.T, bot store.Bot) []string {
	t.Helper()
	record, err := test.store.Session(context.Background(), bot.SessionID)
	if err != nil {
		t.Fatalf("read bot session: %v", err)
	}
	test.harness.mutex.Lock()
	defer test.harness.mutex.Unlock()
	return append([]string(nil), test.harness.prompts[record.HarnessSessionID]...)
}

func (test fixture) groupMessages(t *testing.T, group api.Group) []store.Item {
	t.Helper()
	items, err := test.store.Items(context.Background(), group.SessionID)
	if err != nil {
		t.Fatalf("read group items: %v", err)
	}
	return items
}

func (test fixture) botOfHarnessSession(t *testing.T, harnessSessionID string) string {
	t.Helper()
	records, _ := test.store.Sessions(context.Background())
	for _, record := range records {
		if record.HarnessSessionID == harnessSessionID {
			return record.BotID
		}
	}
	return ""
}
