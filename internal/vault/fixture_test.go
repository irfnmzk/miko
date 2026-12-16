package vault

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type fixture struct {
	service *Service
	store   *store.Store
	cards   *fakeCards
	machine *fakeComputers
	guest   map[string]bool
}

type postedCard struct {
	item    store.Item
	request session.SecretCardRequest
	state   api.SecretCardState
	note    string
}

type fakeCards struct {
	mutex sync.Mutex
	cards []*postedCard
}

type fakeComputers struct {
	mutex   sync.Mutex
	files   map[string][]computer.SecretFile
	cleared []string
	logins  [][]byte
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	cards := &fakeCards{}
	machine := &fakeComputers{files: map[string][]computer.SecretFile{}}
	guest := map[string]bool{}
	service := NewService(Options{
		Store:  database,
		Sealer: secret.ForHome(directory),
		Cards: Cards{
			Add:         cards.add,
			Find:        cards.find,
			Settle:      cards.settle,
			IsGuestTurn: func(ctx context.Context, sessionID string) bool { return guest[sessionID] },
		},
		Computers: Computers{WriteFiles: machine.writeFiles, ClearFiles: machine.clearFiles, FillLogin: machine.fillLogin},
	})
	return fixture{service: service, store: database, cards: cards, machine: machine, guest: guest}
}

func (cards *fakeCards) add(ctx context.Context, request session.SecretCardRequest) (store.Item, error) {
	cards.mutex.Lock()
	defer cards.mutex.Unlock()
	item := store.Item{ID: "card-" + string(rune('a'+len(cards.cards))), SessionID: request.ChatSessionID, Kind: store.ItemSecret}
	cards.cards = append(cards.cards, &postedCard{item: item, request: request, state: api.SecretCardPending})
	return item, nil
}

func (cards *fakeCards) find(ctx context.Context, itemID string) (store.Item, api.SecretCard, error) {
	card := cards.byID(itemID)
	if card == nil {
		return store.Item{}, api.SecretCard{}, store.ErrNotFound
	}
	return card.item, card.request.Card, nil
}

func (cards *fakeCards) settle(ctx context.Context, itemID string, state api.SecretCardState, note string) (store.Item, error) {
	card := cards.byID(itemID)
	if card == nil {
		return store.Item{}, store.ErrNotFound
	}
	cards.mutex.Lock()
	defer cards.mutex.Unlock()
	card.state, card.note = state, note
	return card.item, nil
}

func (cards *fakeCards) byID(itemID string) *postedCard {
	cards.mutex.Lock()
	defer cards.mutex.Unlock()
	for _, card := range cards.cards {
		if card.item.ID == itemID {
			return card
		}
	}
	return nil
}

func (cards *fakeCards) last(t *testing.T) *postedCard {
	t.Helper()
	cards.mutex.Lock()
	defer cards.mutex.Unlock()
	if len(cards.cards) == 0 {
		t.Fatal("expected a card")
	}
	return cards.cards[len(cards.cards)-1]
}

func (cards *fakeCards) count() int {
	cards.mutex.Lock()
	defer cards.mutex.Unlock()
	return len(cards.cards)
}

func (machine *fakeComputers) writeFiles(ctx context.Context, botID string, files []computer.SecretFile) error {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.files[botID] = files
	return nil
}

func (machine *fakeComputers) clearFiles(ctx context.Context, botID string) error {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	delete(machine.files, botID)
	machine.cleared = append(machine.cleared, botID)
	return nil
}

func (machine *fakeComputers) fillLogin(ctx context.Context, botID string, request []byte) (string, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.logins = append(machine.logins, request)
	return "signed in", nil
}

func addMember(t *testing.T, test fixture, id string) context.Context {
	t.Helper()
	now := time.Now()
	record := store.Member{ID: id, Role: "member", CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateMember(context.Background(), record); err != nil {
		t.Fatalf("create member: %v", err)
	}
	return member.WithCurrent(context.Background(), record)
}

func addBot(t *testing.T, test fixture, id string, ownerID string) store.Bot {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	chat := store.Session{ID: "chat-" + id, Title: id, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateSession(ctx, chat); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	bot := store.Bot{ID: id, OwnerID: ownerID, Name: id, SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateBot(ctx, bot); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	return bot
}

func saveSecret(t *testing.T, test fixture, ctx context.Context, name string, fields ...api.SecretFieldInput) {
	t.Helper()
	if _, err := test.service.Save(ctx, api.SaveSecretRequest{Name: name, Fields: fields}); err != nil {
		t.Fatalf("save %s: %v", name, err)
	}
}

func field(name string, value string) api.SecretFieldInput {
	return api.SecretFieldInput{Name: name, Value: value}
}

func fileField(name string, value string) api.SecretFieldInput {
	return api.SecretFieldInput{Name: name, File: true, Value: value}
}

type fakeMachine struct {
	files  map[string][]byte
	output []byte
	last   harness.MachineCommand
}

type fakeProcess struct {
	output []byte
}

func (machine *fakeMachine) ReadFile(ctx context.Context, path string) ([]byte, error) {
	return machine.files[path], nil
}

func (machine *fakeMachine) WriteFile(ctx context.Context, path string, content io.Reader) error {
	var buffer bytes.Buffer
	buffer.ReadFrom(content)
	machine.files[path] = buffer.Bytes()
	return nil
}

func (machine *fakeMachine) Start(ctx context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.last = command
	return fakeProcess{output: machine.output}, nil
}

func (process fakeProcess) Output() []byte        { return process.output }
func (process fakeProcess) Done() <-chan struct{} { return nil }
func (process fakeProcess) ExitCode() int         { return 0 }
func (process fakeProcess) Kill()                 {}
