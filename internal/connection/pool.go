package connection

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type pool struct {
	service *Service
	mutex   sync.Mutex
	entries map[string]*poolEntry
}

type poolEntry struct {
	mutex   sync.Mutex
	session *mcp.ClientSession
}

func newPool(service *Service) *pool {
	return &pool{service: service, entries: map[string]*poolEntry{}}
}

func (pool *pool) entry(connectionID string) *poolEntry {
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	entry, found := pool.entries[connectionID]
	if !found {
		entry = &poolEntry{}
		pool.entries[connectionID] = entry
	}
	return entry
}

func (pool *pool) session(ctx context.Context, connection store.Connection) (*mcp.ClientSession, error) {
	entry := pool.entry(connection.ID)
	entry.mutex.Lock()
	defer entry.mutex.Unlock()
	if entry.session != nil {
		return entry.session, nil
	}
	session, err := pool.service.openSession(ctx, connection)
	if err != nil {
		return nil, err
	}
	entry.session = session
	return session, nil
}

func (pool *pool) adopt(connectionID string, session *mcp.ClientSession) {
	entry := pool.entry(connectionID)
	entry.mutex.Lock()
	previous := entry.session
	entry.session = session
	entry.mutex.Unlock()
	if previous != nil && previous != session {
		previous.Close()
	}
}

func (pool *pool) drop(connectionID string, stale *mcp.ClientSession) {
	entry := pool.entry(connectionID)
	entry.mutex.Lock()
	defer entry.mutex.Unlock()
	if entry.session == stale && stale != nil {
		stale.Close()
		entry.session = nil
	}
}

func (pool *pool) close(connectionID string) {
	pool.mutex.Lock()
	entry := pool.entries[connectionID]
	delete(pool.entries, connectionID)
	pool.mutex.Unlock()
	if entry == nil {
		return
	}
	entry.mutex.Lock()
	defer entry.mutex.Unlock()
	if entry.session != nil {
		entry.session.Close()
		entry.session = nil
	}
}

func (pool *pool) closeAll() {
	pool.mutex.Lock()
	ids := make([]string, 0, len(pool.entries))
	for id := range pool.entries {
		ids = append(ids, id)
	}
	pool.mutex.Unlock()
	for _, id := range ids {
		pool.close(id)
	}
}

func (service *Service) openSession(ctx context.Context, connection store.Connection) (*mcp.ClientSession, error) {
	transport, err := service.transportFor(ctx, connection)
	if err != nil {
		return nil, err
	}
	reference := &connectionReference{id: connection.ID}
	connectContext, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return service.connectTransport(connectContext, reference, transport)
}

func (service *Service) connectTransport(ctx context.Context, reference *connectionReference, transport *mcp.StreamableClientTransport) (*mcp.ClientSession, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: clientName, Version: clientVersion}, &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {
			if id := reference.get(); id != "" {
				go service.resync(id)
			}
		},
	})
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", transport.Endpoint, err)
	}
	return session, nil
}

func (service *Service) transportFor(ctx context.Context, connection store.Connection) (*mcp.StreamableClientTransport, error) {
	transport := &mcp.StreamableClientTransport{Endpoint: connection.URL, HTTPClient: service.httpClient, DisableStandaloneSSE: true, MaxRetries: 1}
	if api.ConnectionAuthKind(connection.AuthKind) == api.ConnectionAuthNone {
		return transport, nil
	}
	saved, err := service.credentialsOf(ctx, connection.ID)
	if err != nil {
		return nil, err
	}
	if saved.OAuth == nil {
		return nil, errNeedsSignIn
	}
	transport.OAuthHandler = service.storedOAuth(connection.ID, saved.OAuth)
	return transport, nil
}

func (service *Service) credentialsOf(ctx context.Context, connectionID string) (credentials, error) {
	sealed, err := service.options.Store.ConnectionSecret(ctx, connectionID)
	if errors.Is(err, store.ErrNotFound) {
		return credentials{}, errNeedsSignIn
	}
	if err != nil {
		return credentials{}, err
	}
	return service.openCredentials(sealed)
}

func isSessionGone(err error) bool {
	return errors.Is(err, mcp.ErrSessionMissing) || errors.Is(err, mcp.ErrConnectionClosed)
}
