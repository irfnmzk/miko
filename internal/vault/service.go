package vault

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type Publisher interface {
	PublishTo(memberID string, event api.Event)
}

type Computers struct {
	WriteFiles func(ctx context.Context, botID string, files []computer.SecretFile) error
	ClearFiles func(ctx context.Context, botID string) error
	FillLogin  func(ctx context.Context, botID string, request []byte) (string, error)
}

type Cards struct {
	Add          func(ctx context.Context, request session.SecretCardRequest) (store.Item, error)
	Find         func(ctx context.Context, itemID string) (store.Item, api.SecretCard, error)
	Settle       func(ctx context.Context, itemID string, state api.SecretCardState, note string) (store.Item, error)
	RequireActor func(ctx context.Context, item store.Item) error
	IsGuestTurn  func(ctx context.Context, botSessionID string) bool
}

type Options struct {
	Store      *store.Store
	Sealer     *secret.Sealer
	Cards      Cards
	Publisher  Publisher
	Computers  Computers
	BotChanged func(ctx context.Context, botID string)
	Now        func() time.Time
}

type Service struct {
	options Options
	mutex   sync.Mutex
	armed   map[string]*armedBot
	grants  map[grant]time.Time
	scrubs  map[string][]scrubValue
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{
		options: options,
		armed:   map[string]*armedBot{},
		grants:  map[grant]time.Time{},
		scrubs:  map[string][]scrubValue{},
	}
}

func (service *Service) publishVault(memberID string) {
	if service.options.Publisher != nil {
		service.options.Publisher.PublishTo(memberID, api.Event{Type: api.EventVaultChanged})
	}
}

func (service *Service) botChanged(ctx context.Context, botID string) {
	if service.options.BotChanged != nil {
		service.options.BotChanged(ctx, botID)
	}
}

func newID() string {
	random := make([]byte, 8)
	rand.Read(random)
	return hex.EncodeToString(random)
}

func (service *Service) SetBotChanged(changed func(ctx context.Context, botID string)) {
	service.options.BotChanged = changed
}
