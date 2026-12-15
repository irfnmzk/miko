package connection

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"golang.org/x/oauth2"
)

const refreshEarly = 60 * time.Second

var errNeedsSignIn = errors.New("this connection needs the user to sign in again")

type storedOAuth struct {
	service      *Service
	connectionID string
	mutex        sync.Mutex
	credentials  *oauthCredentials
	source       oauth2.TokenSource
}

func (service *Service) storedOAuth(connectionID string, saved *oauthCredentials) *storedOAuth {
	return &storedOAuth{service: service, connectionID: connectionID, credentials: saved}
}

func (handler *storedOAuth) TokenSource(context.Context) (oauth2.TokenSource, error) {
	handler.mutex.Lock()
	defer handler.mutex.Unlock()
	if handler.source == nil {
		handler.source = handler.service.savingTokenSource(handler.connectionID, handler.credentials)
	}
	return handler.source, nil
}

func (handler *storedOAuth) Authorize(ctx context.Context, request *http.Request, response *http.Response) error {
	response.Body.Close()
	handler.mutex.Lock()
	defer handler.mutex.Unlock()
	token, err := handler.service.forceRefresh(handler.credentials)
	if err != nil {
		go handler.service.markNeedsSignIn(handler.connectionID, "Sign-in expired.")
		return errNeedsSignIn
	}
	handler.credentials.Token = token
	handler.service.saveOAuth(handler.connectionID, handler.credentials)
	handler.source = handler.service.savingTokenSource(handler.connectionID, handler.credentials)
	return nil
}

func (service *Service) oauthContext() context.Context {
	return context.WithValue(context.Background(), oauth2.HTTPClient, service.httpClient)
}

func (service *Service) forceRefresh(saved *oauthCredentials) (*oauth2.Token, error) {
	if saved.Token == nil || saved.Token.RefreshToken == "" {
		return nil, errNeedsSignIn
	}
	expired := *saved.Token
	expired.Expiry = time.Unix(1, 0)
	return saved.config().TokenSource(service.oauthContext(), &expired).Token()
}

func (service *Service) savingTokenSource(connectionID string, saved *oauthCredentials) oauth2.TokenSource {
	base := saved.config().TokenSource(service.oauthContext(), saved.Token)
	saving := &savingSource{base: base, last: saved.Token, save: func(token *oauth2.Token) {
		saved.Token = token
		service.saveOAuth(connectionID, saved)
	}}
	return oauth2.ReuseTokenSourceWithExpiry(saved.Token, saving, refreshEarly)
}

type savingSource struct {
	base  oauth2.TokenSource
	mutex sync.Mutex
	last  *oauth2.Token
	save  func(token *oauth2.Token)
}

func (source *savingSource) Token() (*oauth2.Token, error) {
	token, err := source.base.Token()
	if err != nil {
		return nil, err
	}
	source.mutex.Lock()
	defer source.mutex.Unlock()
	if source.last == nil || source.last.AccessToken != token.AccessToken {
		source.last = token
		source.save(token)
	}
	return token, nil
}

func (service *Service) saveOAuth(connectionID string, saved *oauthCredentials) {
	sealed, err := service.sealCredentials(credentials{OAuth: saved})
	if err != nil {
		return
	}
	service.options.Store.SaveConnectionSecret(context.Background(), connectionID, sealed)
}

func (service *Service) markNeedsSignIn(connectionID string, reason string) {
	ctx := context.Background()
	connection, err := service.options.Store.Connection(ctx, connectionID)
	if err != nil || connection.Status == string(api.ConnectionNeedsSignIn) {
		return
	}
	connection.Status = string(api.ConnectionNeedsSignIn)
	connection.LastError = reason
	connection.UpdatedAt = service.options.Now()
	if service.options.Store.UpdateConnection(ctx, connection) == nil {
		service.publishConnections()
	}
}
