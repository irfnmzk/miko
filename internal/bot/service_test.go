package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/inbox"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type fakeHarness struct {
	mutex      sync.Mutex
	listener   harness.Listener
	prompts    []string
	setups     []harness.Setup
	resumeErr  error
	onPrompt   func(cwd string)
	onTurn     func(cwd string, text string)
	cwds       map[string]string
	sessionNum int
}

func (fake *fakeHarness) ID() string       { return "kiro" }
func (fake *fakeHarness) CostUnit() string { return harness.UnitCredits }
func (fake *fakeHarness) Catalog(context.Context) harness.Catalog {
	return harness.Catalog{ID: "kiro", Name: "Kiro", Available: true}
}
func (fake *fakeHarness) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.setups = append(fake.setups, setup)
	fake.sessionNum++
	id := "kiro-session-" + string(rune('0'+fake.sessionNum))
	fake.rememberCwd(id, setup.Cwd)
	return id, nil
}
func (fake *fakeHarness) ResumeSession(ctx context.Context, id string, setup harness.Setup) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.setups = append(fake.setups, setup)
	fake.rememberCwd(id, setup.Cwd)
	return fake.resumeErr
}
func (fake *fakeHarness) Configure(context.Context, string, harness.Selection) error { return nil }
func (fake *fakeHarness) RunCommand(context.Context, string, string) error           { return nil }
func (fake *fakeHarness) CanSteer() bool                                             { return false }
func (fake *fakeHarness) Steer(context.Context, string, string) error                { return nil }
func (fake *fakeHarness) TakeBackSteers(context.Context, string) []string            { return nil }
func (fake *fakeHarness) Cancel(string) error                                        { return nil }
func (fake *fakeHarness) Close(context.Context) error                                { return nil }
func (fake *fakeHarness) Prompt(ctx context.Context, id string, prompt harness.Prompt) (harness.StopReason, error) {
	fake.mutex.Lock()
	fake.prompts = append(fake.prompts, prompt.Text)
	onPrompt := fake.onPrompt
	onTurn := fake.onTurn
	cwd := fake.setups[len(fake.setups)-1].Cwd
	if known, found := fake.cwds[id]; found {
		cwd = known
	}
	fake.mutex.Unlock()
	if onPrompt != nil {
		onPrompt(cwd)
	}
	if onTurn != nil {
		onTurn(cwd, prompt.Text)
	}
	fake.listener(harness.Event{HarnessSessionID: id, Kind: harness.EventTextDelta, Text: "Hi! What should I do?"})
	return harness.StopEndTurn, nil
}

func (fake *fakeHarness) rememberCwd(id string, cwd string) {
	if fake.cwds == nil {
		fake.cwds = map[string]string{}
	}
	fake.cwds[id] = cwd
}

func (fake *fakeHarness) lastPrompt() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.prompts[len(fake.prompts)-1]
}

func (fake *fakeHarness) promptsContaining(text string) []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	matching := []string{}
	for _, prompt := range fake.prompts {
		if strings.Contains(prompt, text) {
			matching = append(matching, prompt)
		}
	}
	return matching
}

type nopPublisher struct{}

func (nopPublisher) Publish(api.Event) {}

func (nopPublisher) PublishTo(string, api.Event) {}

type recordingPublisher struct {
	mutex  sync.Mutex
	events []publishedEvent
}

type publishedEvent struct {
	memberID string
	event    api.Event
}

func (publisher *recordingPublisher) Publish(event api.Event) {
	publisher.PublishTo("", event)
}

func (publisher *recordingPublisher) PublishTo(memberID string, event api.Event) {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	publisher.events = append(publisher.events, publishedEvent{memberID: memberID, event: event})
}

func (publisher *recordingPublisher) clear() {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	publisher.events = nil
}

func (publisher *recordingPublisher) has(memberID string, eventType api.EventType) bool {
	publisher.mutex.Lock()
	defer publisher.mutex.Unlock()
	for _, sent := range publisher.events {
		if sent.memberID == memberID && sent.event.Type == eventType {
			return true
		}
	}
	return false
}

type fixture struct {
	bots      *Service
	sessions  *session.Service
	harness   *fakeHarness
	store     *store.Store
	publisher *recordingPublisher
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	publisher := &recordingPublisher{}
	fake := &fakeHarness{}
	sessions := session.NewService(session.Options{Store: database, Harnesses: []harness.Harness{fake}, Publisher: publisher})
	fake.listener = sessions.HandleHarnessEvent
	bots := NewService(Options{Store: database, Sessions: sessions, Publisher: publisher, Root: filepath.Join(directory, "bots"), ToolsURL: "http://127.0.0.1:7420/mcp", Inbox: inbox.ForBotChats(database, sessions, time.Millisecond)})
	sessions.SetHooks(bots)
	sessions.SetTurnListener(bots.OnTurnFinished)
	return fixture{bots: bots, sessions: sessions, harness: fake, store: database, publisher: publisher}
}

func waitIdle(t *testing.T, test fixture, sessionID string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for test.sessions.IsRunning(sessionID) {
		if time.Now().After(deadline) {
			t.Fatal("turn did not finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func createBot(t *testing.T, test fixture) api.Bot {
	t.Helper()
	created, err := test.bots.Create(context.Background(), api.CreateBotRequest{Name: "Homelab watch"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	waitIdle(t, test, created.SessionID)
	return created
}

func items(t *testing.T, test fixture, sessionID string) []api.Item {
	t.Helper()
	listed, err := test.sessions.Items(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	return listed
}

func TestRemovingSharedMemberPublishesBotRemoved(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	now := time.Now()
	owner := store.Member{ID: "owner", Role: store.RoleOwner, CreatedAt: now, UpdatedAt: now}
	memberToRemove := store.Member{ID: "rina", Role: store.RoleMember, CreatedAt: now, UpdatedAt: now}
	for _, person := range []store.Member{owner, memberToRemove} {
		if err := test.store.CreateMember(ctx, person); err != nil {
			t.Fatalf("create member: %v", err)
		}
	}
	if err := test.store.CreateSession(ctx, store.Session{ID: "chat", BotID: "bot", Location: session.LocationBot, Cwd: t.TempDir(), Harness: "kiro", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := test.store.CreateBot(ctx, store.Bot{ID: "bot", OwnerID: owner.ID, Name: "Scout", SessionID: "chat", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if err := test.store.SetBotShares(ctx, "bot", []string{memberToRemove.ID}, false); err != nil {
		t.Fatalf("share bot: %v", err)
	}
	test.publisher.clear()
	shares := []string{}
	shareWithAll := false

	if _, err := test.bots.Update(member.WithCurrent(ctx, owner), "bot", api.UpdateBotRequest{ShareWith: shares, ShareWithAll: &shareWithAll}); err != nil {
		t.Fatalf("remove share: %v", err)
	}
	if !test.publisher.has(memberToRemove.ID, api.EventBotRemoved) {
		t.Fatal("expected removed member to receive bot.removed")
	}
	if !test.publisher.has(owner.ID, api.EventBotChanged) {
		t.Fatal("expected owner to receive bot.changed")
	}
}

func TestCreatingABotGreetsWithItsContextAndTools(t *testing.T) {
	test := newFixture(t)

	created := createBot(t, test)

	prompt := test.harness.lastPrompt()
	if !strings.Contains(prompt, "You are Homelab watch") || !strings.Contains(prompt, "Your job: not set yet.") || !strings.Contains(prompt, "You were just created") {
		t.Fatalf("unexpected first prompt %q", prompt)
	}
	setup := test.harness.setups[0]
	if len(setup.ToolServers) != 1 || !strings.HasPrefix(setup.ToolServers[0].Headers[0].Value, "Bearer ") {
		t.Fatalf("expected the miko tool server, got %+v", setup)
	}
	listed := items(t, test, created.SessionID)
	if len(listed) != 1 || listed[0].Role != "assistant" {
		t.Fatalf("expected only the greeting, got %+v", listed)
	}
	sessions, _ := test.sessions.SessionsOf(context.Background(), "")
	if len(sessions) != 1 || sessions[0].Location != session.LocationBot || sessions[0].Model != "" {
		t.Fatalf("expected the bot chat listed as a bot location, got %+v", sessions)
	}
}

func setJobThroughTools(t *testing.T, test fixture, botID string, job string) {
	t.Helper()
	token := strings.TrimPrefix(test.bots.toolServer(botID).Headers[0].Value, "Bearer ")
	tools, found := test.bots.ResolveTools(token)
	if !found {
		t.Fatal("token did not resolve")
	}
	arguments, _ := json.Marshal(map[string]string{"job": job})
	if _, err := tools.Call(context.Background(), "set_job", arguments); err != nil {
		t.Fatalf("set job: %v", err)
	}
}

func TestTheBotSetsItsJobWithoutAnythingInTheChat(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	ctx := context.Background()
	before := len(items(t, test, created.SessionID))

	setJobThroughTools(t, test, created.ID, "Watch the NAS disks.")

	bots, _ := test.bots.List(ctx)
	if bots[0].Job.Version != 1 || bots[0].Job.Text != "Watch the NAS disks." || bots[0].Job.Source != sourceBot {
		t.Fatalf("unexpected job %+v", bots[0].Job)
	}
	if after := len(items(t, test, created.SessionID)); after != before {
		t.Fatalf("expected no chat items for a job change, got %d new", after-before)
	}
	test.sessions.SendMessage(ctx, created.SessionID, api.SendMessageRequest{Text: "status?"})
	waitIdle(t, test, created.SessionID)
	if prompt := test.harness.lastPrompt(); strings.Contains(prompt, "Your job was changed") {
		t.Fatalf("the bot set its own job, so it must not be told again: %q", prompt)
	}
}

func TestARestoredJobReachesTheNextTurn(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	ctx := context.Background()
	setJobThroughTools(t, test, created.ID, "First job.")
	setJobThroughTools(t, test, created.ID, "Second job.")

	restored, err := test.bots.RestoreJob(ctx, created.ID, 1)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	test.sessions.SendMessage(ctx, created.SessionID, api.SendMessageRequest{Text: "status?"})
	waitIdle(t, test, created.SessionID)

	if restored.Job.Version != 3 || restored.Job.Text != "First job." || restored.Job.Source != sourceRestored {
		t.Fatalf("unexpected restored job %+v", restored.Job)
	}
	if prompt := test.harness.lastPrompt(); !strings.Contains(prompt, "Your job was changed") || !strings.Contains(prompt, "First job.") {
		t.Fatalf("expected the restored job in the next turn, got %q", prompt)
	}
}

func TestOnlyTheBotsOwnTokenWorks(t *testing.T) {
	test := newFixture(t)
	createBot(t, test)

	if _, found := test.bots.ResolveTools("forged"); found {
		t.Fatal("expected a forged token to be refused")
	}
}

func TestMemorySavesStayOutOfTheChat(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	test.harness.onPrompt = func(cwd string) {
		test.bots.ChangeMemory(context.Background(), created.ID, "memory", []memoryOperation{{Action: "add", Content: "favorite color: blue"}})
	}

	test.sessions.SendMessage(context.Background(), created.SessionID, api.SendMessageRequest{Text: "remember my favorite color is blue"})
	waitIdle(t, test, created.SessionID)

	listed := items(t, test, created.SessionID)
	last := listed[len(listed)-1]
	if last.Kind != api.ItemMessage || last.Role != "assistant" {
		t.Fatalf("expected the reply last, got %+v", last)
	}
	memory, _ := test.bots.Memory(context.Background(), created.ID)
	if memory.Text != "favorite color: blue" {
		t.Fatalf("expected the memory to be readable, got %q", memory.Text)
	}
}

func TestALostSessionIsRebuiltFromTheChat(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	test.harness.resumeErr = errors.New("session not found")

	test.sessions.SendMessage(context.Background(), created.SessionID, api.SendMessageRequest{Text: "are you there?"})
	waitIdle(t, test, created.SessionID)

	prompt := test.harness.lastPrompt()
	if !strings.Contains(prompt, "<miko_bot>") || !strings.Contains(prompt, "Recent conversation") || !strings.Contains(prompt, "You: Hi! What should I do?") {
		t.Fatalf("expected a rebuilt session with the handoff, got %q", prompt)
	}
	if strings.Contains(prompt, "User: are you there?") {
		t.Fatal("the new message must not be repeated in the handoff")
	}
}

func TestANewBotGetsACompleteRandomPicture(t *testing.T) {
	test := newFixture(t)

	created := createBot(t, test)

	picture := created.Picture
	if !slices.Contains(pictureShapes, picture.Shape) || !slices.Contains(pictureEyes, picture.Eyes) || !slices.Contains(pictureMouths, picture.Mouth) || !slices.Contains(pictureColors, picture.Color) {
		t.Fatalf("expected every part to be filled from the lists, got %+v", picture)
	}
}

func TestPicturePartsAreCheckedAndKept(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	ctx := context.Background()

	wanted := api.BotPicture{Shape: "crown", Eyes: "specs", Mouth: "cat", Color: "lime"}
	updated, err := test.bots.Update(ctx, created.ID, api.UpdateBotRequest{Picture: &wanted})
	if err != nil || updated.Picture != wanted {
		t.Fatalf("expected the picture to be saved, got %+v, %v", updated.Picture, err)
	}
	bots, _ := test.bots.List(ctx)
	if bots[0].Picture != wanted {
		t.Fatalf("expected the picture to be stored, got %+v", bots[0].Picture)
	}
	if _, err := test.bots.Update(ctx, created.ID, api.UpdateBotRequest{Picture: &api.BotPicture{Shape: "cloud", Eyes: "dot", Mouth: "smile", Color: "blue"}}); err == nil {
		t.Fatal("expected an unknown shape to be refused")
	}
}

func callTool(t *testing.T, test fixture, botID string, name string, arguments map[string]any) (mcp.Result, error) {
	t.Helper()
	token := strings.TrimPrefix(test.bots.toolServer(botID).Headers[0].Value, "Bearer ")
	tools, found := test.bots.ResolveTools(token)
	if !found {
		t.Fatal("token did not resolve")
	}
	encoded, _ := json.Marshal(arguments)
	return tools.Call(context.Background(), name, encoded)
}

func TestRequestTakeoverPutsAPendingCardInTheBotChat(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	reply, err := callTool(t, test, created.ID, "request_takeover", map[string]any{"reason": "Solve the captcha on example.com"})

	if err != nil || !strings.Contains(reply.Text, "end your turn") {
		t.Fatalf("unexpected tool reply %q, %v", reply, err)
	}
	var requests []api.Item
	for _, item := range items(t, test, created.SessionID) {
		if item.Kind == api.ItemTakeover {
			requests = append(requests, item)
		}
	}
	if len(requests) != 1 || requests[0].Text != "Solve the captcha on example.com" || requests[0].Takeover.State != api.TakeoverPending {
		t.Fatalf("expected one pending takeover card, got %+v", requests)
	}
}

func TestRequestTakeoverNeedsAReason(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	_, err := callTool(t, test, created.ID, "request_takeover", map[string]any{"reason": "  "})

	if err == nil {
		t.Fatal("an empty reason must be refused")
	}
}

func TestTheBotCreatesARoutineAndSeesItInItsNextSession(t *testing.T) {
	test := newFixture(t)
	test.bots.options.Routines = routine.NewService(routine.Options{Store: test.store, Sessions: test.sessions, Publisher: nopPublisher{}})
	created := createBot(t, test)

	reply, err := callTool(t, test, created.ID, "create_routine", map[string]any{
		"name":         "GitHub check",
		"instructions": "Tell me which pull requests need my review.",
		"schedule":     map[string]any{"weekdays": []string{"mon", "tue", "wed", "thu", "fri"}, "at": "08:00"},
	})
	startNewSession(test, created.ID)
	test.sessions.SendMessage(context.Background(), created.SessionID, api.SendMessageRequest{Text: "hi"})
	waitIdle(t, test, created.SessionID)

	if err != nil || !strings.Contains(reply.Text, "Weekdays 08:00") {
		t.Fatalf("unexpected tool reply %q, %v", reply.Text, err)
	}
	if prompt := test.harness.lastPrompt(); !strings.Contains(prompt, "- GitHub check (Weekdays 08:00): Tell me which pull requests need my review.") {
		t.Fatalf("expected the routine listed in the prompt, got %q", prompt)
	}
}

func TestABadScheduleIsExplainedToTheBot(t *testing.T) {
	test := newFixture(t)
	test.bots.options.Routines = routine.NewService(routine.Options{Store: test.store, Sessions: test.sessions, Publisher: nopPublisher{}})
	created := createBot(t, test)

	_, err := callTool(t, test, created.ID, "create_routine", map[string]any{
		"name": "Soon", "instructions": "Do it.", "schedule": map[string]any{"every": "10s"},
	})

	if err == nil || !strings.Contains(err.Error(), "at least 1 minute") {
		t.Fatalf("expected the schedule error, got %v", err)
	}
}

func TestListRoutinesShowsTheLastFiveRunsNewestFirst(t *testing.T) {
	test := newFixture(t)
	test.bots.options.Routines = routine.NewService(routine.Options{Store: test.store, Sessions: test.sessions, Publisher: nopPublisher{}})
	created := createBot(t, test)
	callTool(t, test, created.ID, "create_routine", map[string]any{
		"name": "Disk check", "instructions": "Check the disks.", "schedule": map[string]any{"every": "1h"},
	})
	routines, _ := test.bots.options.Routines.Routines(context.Background(), created.ID)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for index, status := range []store.RunStatus{store.RunPosted, store.RunQuiet, store.RunFailed, store.RunQuiet, store.RunPosted, store.RunPosted} {
		run := store.RoutineRun{ID: newID(), RoutineID: routines[0].ID, BotID: created.ID, RoutineName: "Disk check", Status: status, Result: fmt.Sprintf("result %d", index), StartedAt: start.Add(time.Duration(index) * time.Hour)}
		test.store.CreateRun(context.Background(), run)
	}

	reply, _ := callTool(t, test, created.ID, "list_routines", map[string]any{})

	if strings.Count(reply.Text, "\n  - ") != 5 || strings.Contains(reply.Text, "result 0") {
		t.Fatalf("expected the 5 newest runs, got %q", reply.Text)
	}
	if strings.Index(reply.Text, "result 5") > strings.Index(reply.Text, "result 4") || !strings.Contains(reply.Text, "nothing new") || !strings.Contains(reply.Text, "failed: result 2") {
		t.Fatalf("expected newest first with quiet and failed runs, got %q", reply.Text)
	}
}

func TestTheBotCanWithdrawItsOpenTakeoverRequest(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	callTool(t, test, created.ID, "request_takeover", map[string]any{"reason": "Sign in to GitHub"})

	reply, err := callTool(t, test, created.ID, "cancel_takeover", map[string]any{})
	_, again := callTool(t, test, created.ID, "cancel_takeover", map[string]any{})

	if err != nil || !strings.Contains(reply.Text, "Withdrawn") || again == nil {
		t.Fatalf("expected one withdrawal then an error, got %q %v %v", reply.Text, err, again)
	}
}

func TestTheBotListCarriesTheLastReply(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	listed, err := test.bots.List(context.Background())

	if err != nil || len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("expected the bot listed, got %+v (%v)", listed, err)
	}
	if listed[0].LastReply != "Hi! What should I do?" || listed[0].LastReplyAt == "" {
		t.Fatalf("expected the greeting as the last reply, got %q at %q", listed[0].LastReply, listed[0].LastReplyAt)
	}
}

func TestALongReplyIsCutForTheList(t *testing.T) {
	long := strings.Repeat("é", lastReplyLength+50)

	if got := firstRunes(long, lastReplyLength); len([]rune(got)) != lastReplyLength {
		t.Fatalf("expected %d characters, got %d", lastReplyLength, len([]rune(got)))
	}
}

func startNewSession(test fixture, botID string) {
	test.bots.mutex.Lock()
	delete(test.bots.injected, botID)
	test.bots.mutex.Unlock()
}
