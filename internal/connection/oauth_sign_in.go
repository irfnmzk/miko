package connection

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"
)

const (
	signInTimeout    = 10 * time.Minute
	signInStartLimit = 30 * time.Second
	callbackWait     = 60 * time.Second
	finishedKeptFor  = 10 * time.Minute
	CallbackPath     = "/api/connections/oauth/callback"
)

type signInRequest struct {
	draft       connectionDraft
	origin      string
	onConnected func(ctx context.Context, connection store.Connection)
}

type connectionDraft struct {
	existingID string
	ownerID    string
	url        string
	title      string
	icon       string
	website    string
}

type callbackResult struct {
	result *auth.AuthorizationResult
	err    error
}

type signInFlow struct {
	id           string
	authorizeURL chan string
	callbacks    chan callbackResult
	done         chan struct{}
	cancel       context.CancelFunc
	mutex        sync.Mutex
	state        api.SignInState
	captured     *oauthCredentials
}

type signIns struct {
	mutex   sync.Mutex
	byID    map[string]*signInFlow
	byState map[string]*signInFlow
}

func newSignIns() *signIns {
	return &signIns{byID: map[string]*signInFlow{}, byState: map[string]*signInFlow{}}
}

func (registry *signIns) add(flow *signInFlow) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	registry.byID[flow.id] = flow
}

func (registry *signIns) bindState(state string, flow *signInFlow) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	registry.byState[state] = flow
}

func (registry *signIns) takeState(state string) *signInFlow {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	flow := registry.byState[state]
	delete(registry.byState, state)
	return flow
}

func (registry *signIns) find(id string) *signInFlow {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	return registry.byID[id]
}

func (registry *signIns) forget(flow *signInFlow) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	delete(registry.byID, flow.id)
	for state, candidate := range registry.byState {
		if candidate == flow {
			delete(registry.byState, state)
		}
	}
}

func (registry *signIns) cancelAll() {
	registry.mutex.Lock()
	flows := make([]*signInFlow, 0, len(registry.byID))
	for _, flow := range registry.byID {
		flows = append(flows, flow)
	}
	registry.mutex.Unlock()
	for _, flow := range flows {
		flow.cancel()
	}
}

func (service *Service) startSignIn(request signInRequest) (api.ConnectResponse, error) {
	if err := checkOrigin(request.origin); err != nil {
		return api.ConnectResponse{}, err
	}
	flowContext, cancel := context.WithTimeout(context.Background(), signInTimeout)
	flow := &signInFlow{
		id:           newID(),
		authorizeURL: make(chan string, 1),
		callbacks:    make(chan callbackResult, 1),
		done:         make(chan struct{}),
		cancel:       cancel,
		state:        api.SignInState{Status: api.SignInWaiting},
	}
	handler, err := service.signInHandler(request, flow)
	if err != nil {
		cancel()
		return api.ConnectResponse{}, err
	}
	service.signIns.add(flow)
	go service.runSignIn(flowContext, request, flow, handler)
	return service.awaitAuthorizeURL(flow)
}

func checkOrigin(origin string) error {
	parsed, err := url.Parse(origin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.Path != "" {
		return problem.New("miko needs the page's origin to finish signing in.")
	}
	return nil
}

func (service *Service) awaitAuthorizeURL(flow *signInFlow) (api.ConnectResponse, error) {
	select {
	case authorizeURL := <-flow.authorizeURL:
		return api.ConnectResponse{AuthorizeURL: authorizeURL, SignInID: flow.id}, nil
	case <-flow.done:
		state := flow.snapshot()
		if state.Status == api.SignInFinished {
			return api.ConnectResponse{Connection: state.Connection, SignInID: flow.id}, nil
		}
		return api.ConnectResponse{}, problem.New(state.Error)
	case <-time.After(signInStartLimit):
		flow.cancel()
		return api.ConnectResponse{}, problem.New("The server did not start sign-in in time.")
	}
}

func (service *Service) signInHandler(request signInRequest, flow *signInFlow) (*auth.AuthorizationCodeHandler, error) {
	redirectURL := strings.TrimSuffix(request.origin, "/") + CallbackPath
	config := &auth.AuthorizationCodeHandlerConfig{
		RedirectURL:         redirectURL,
		Client:              service.httpClient,
		RequestRefreshToken: true,
		AuthorizationCodeFetcher: func(ctx context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			return service.fetchCode(ctx, flow, args.URL)
		},
		NewTokenSource: func(ctx context.Context, oauthConfig *oauth2.Config, token *oauth2.Token) (oauth2.TokenSource, error) {
			flow.capture(oauthFromConfig(oauthConfig, token))
			return oauthConfig.TokenSource(ctx, token), nil
		},
	}
	config.DynamicClientRegistrationConfig = &auth.DynamicClientRegistrationConfig{Metadata: &oauthex.ClientRegistrationMetadata{
		RedirectURIs:            []string{redirectURL},
		ClientName:              clientName,
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
		TokenEndpointAuthMethod: "none",
	}}
	handler, err := auth.NewAuthorizationCodeHandler(config)
	if err != nil {
		return nil, fmt.Errorf("prepare sign-in: %w", err)
	}
	return handler, nil
}

func (service *Service) fetchCode(ctx context.Context, flow *signInFlow, authorizeURL string) (*auth.AuthorizationResult, error) {
	parsed, err := url.Parse(authorizeURL)
	if err != nil {
		return nil, fmt.Errorf("read authorization url: %w", err)
	}
	state := parsed.Query().Get("state")
	if state == "" {
		return nil, errors.New("authorization url has no state")
	}
	service.signIns.bindState(state, flow)
	select {
	case flow.authorizeURL <- authorizeURL:
	default:
	}
	select {
	case callback := <-flow.callbacks:
		return callback.result, callback.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (service *Service) runSignIn(ctx context.Context, request signInRequest, flow *signInFlow, handler *auth.AuthorizationCodeHandler) {
	defer flow.cancel()
	transport := &mcp.StreamableClientTransport{
		Endpoint:             request.draft.url,
		HTTPClient:           service.httpClient,
		OAuthHandler:         handler,
		DisableStandaloneSSE: true,
		MaxRetries:           1,
	}
	session, err := service.connectTransport(ctx, &connectionReference{}, transport)
	if err != nil {
		flow.finish(api.SignInState{Status: api.SignInFailed, Error: signInFailure(err)})
		service.forgetLater(flow)
		return
	}
	connection, err := service.saveSignedIn(ctx, request.draft, flow.takeCaptured(), session)
	session.Close()
	if err != nil {
		flow.finish(api.SignInState{Status: api.SignInFailed, Error: err.Error()})
		service.forgetLater(flow)
		return
	}
	if request.onConnected != nil {
		request.onConnected(context.Background(), connection)
	}
	summary := service.summary(context.Background(), connection)
	flow.finish(api.SignInState{Status: api.SignInFinished, Connection: &summary})
	service.forgetLater(flow)
}

func signInFailure(err error) string {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return "Sign-in was not finished in time."
	}
	return "Sign-in failed: " + err.Error()
}

func (service *Service) forgetLater(flow *signInFlow) {
	time.AfterFunc(finishedKeptFor, func() { service.signIns.forget(flow) })
}

func (flow *signInFlow) capture(captured *oauthCredentials) {
	flow.mutex.Lock()
	defer flow.mutex.Unlock()
	flow.captured = captured
}

func (flow *signInFlow) takeCaptured() *oauthCredentials {
	flow.mutex.Lock()
	defer flow.mutex.Unlock()
	return flow.captured
}

func (flow *signInFlow) finish(state api.SignInState) {
	flow.mutex.Lock()
	flow.state = state
	flow.mutex.Unlock()
	close(flow.done)
}

func (flow *signInFlow) snapshot() api.SignInState {
	flow.mutex.Lock()
	defer flow.mutex.Unlock()
	return flow.state
}

func (service *Service) SignInState(id string) (api.SignInState, error) {
	flow := service.signIns.find(id)
	if flow == nil {
		return api.SignInState{}, store.ErrNotFound
	}
	return flow.snapshot(), nil
}

func (service *Service) FinishSignIn(query url.Values) api.SignInState {
	flow := service.signIns.takeState(query.Get("state"))
	if flow == nil {
		return api.SignInState{Status: api.SignInFailed, Error: "This sign-in link is unknown or expired. Start again from miko."}
	}
	result := callbackResult{result: &auth.AuthorizationResult{Code: query.Get("code"), State: query.Get("state"), Iss: query.Get("iss")}}
	if failure := query.Get("error"); failure != "" {
		result = callbackResult{err: fmt.Errorf("the server refused: %s %s", failure, query.Get("error_description"))}
	}
	flow.callbacks <- result
	select {
	case <-flow.done:
	case <-time.After(callbackWait):
		return api.SignInState{Status: api.SignInWaiting}
	}
	return flow.snapshot()
}

type connectionReference struct {
	mutex sync.Mutex
	id    string
}

func (reference *connectionReference) set(id string) {
	reference.mutex.Lock()
	defer reference.mutex.Unlock()
	reference.id = id
}

func (reference *connectionReference) get() string {
	reference.mutex.Lock()
	defer reference.mutex.Unlock()
	return reference.id
}

func (service *Service) revocationURL(ctx context.Context, serverURL string) string {
	parsed, err := url.Parse(serverURL)
	if err != nil {
		return ""
	}
	metadata := service.protectedResourceMetadata(ctx, parsed, nil)
	if metadata == nil {
		return ""
	}
	if authServer := service.authServerMetadata(ctx, metadata); authServer != nil {
		return authServer.RevocationEndpoint
	}
	return ""
}
