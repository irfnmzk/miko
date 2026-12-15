package connection

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	callTimeout    = 30 * time.Second
	checkTimeout   = 15 * time.Second
	keyFileName    = "connections.key"
	clientName     = "miko"
	clientVersion  = "0.1.0"
	maxResultBytes = 1 << 20
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store      *store.Store
	Sessions   *session.Service
	Publisher  Publisher
	Home       string
	AllowLocal bool
	BotChanged func(ctx context.Context, botID string, chatSessionID string)
	Now        func() time.Time
}

type Service struct {
	options    Options
	sealer     *sealer
	httpClient *http.Client
	pool       *pool
	signIns    *signIns
	syncing    sync.Map
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	service := &Service{
		options:    options,
		sealer:     newSealer(filepath.Join(options.Home, keyFileName)),
		httpClient: newHTTPClient(options.AllowLocal, callTimeout),
		signIns:    newSignIns(),
	}
	service.pool = newPool(service)
	return service
}

func (service *Service) Close() {
	service.pool.closeAll()
	service.signIns.cancelAll()
}

func (service *Service) publishConnections() {
	if service.options.Publisher != nil {
		service.options.Publisher.Publish(api.Event{Type: api.EventConnectionsChanged})
	}
}

func (service *Service) botChanged(ctx context.Context, botID string, chatSessionID string) {
	if service.options.BotChanged != nil {
		service.options.BotChanged(ctx, botID, chatSessionID)
	}
}

func newID() string {
	random := make([]byte, 8)
	rand.Read(random)
	return hex.EncodeToString(random)
}
