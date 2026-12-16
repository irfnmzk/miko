package connection

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxNameLength = 24

var nameBreaks = regexp.MustCompile(`[^a-z0-9]+`)

func (service *Service) List(ctx context.Context) ([]api.Connection, error) {
	records, err := service.options.Store.Connections(ctx, member.CurrentID(ctx))
	if err != nil {
		return nil, err
	}
	connections := make([]api.Connection, 0, len(records))
	for _, record := range records {
		connections = append(connections, service.summary(ctx, record))
	}
	return connections, nil
}

func (service *Service) Details(ctx context.Context, id string) (api.ConnectionDetails, error) {
	record, err := service.owned(ctx, id)
	if err != nil {
		return api.ConnectionDetails{}, err
	}
	tools, err := service.options.Store.ConnectionTools(ctx, id)
	if err != nil {
		return api.ConnectionDetails{}, err
	}
	details := api.ConnectionDetails{Connection: service.summary(ctx, record), Tools: make([]api.ConnectionTool, 0, len(tools))}
	for _, tool := range tools {
		details.Tools = append(details.Tools, api.ConnectionTool{
			Name:         tool.Name,
			Title:        tool.Title,
			Description:  tool.Description,
			WriteLooking: tool.WriteLooking,
			Rule:         api.ToolRule(tool.Rule),
			Changed:      tool.Changed,
		})
	}
	return details, nil
}

func (service *Service) summary(ctx context.Context, record store.Connection) api.Connection {
	connection := api.Connection{
		ID:        record.ID,
		Name:      record.Name,
		Title:     record.Title,
		URL:       record.URL,
		Domain:    domainOf(record.URL),
		Icon:      record.Icon,
		Website:   record.Website,
		AuthKind:  api.ConnectionAuthKind(record.AuthKind),
		Status:    api.ConnectionStatus(record.Status),
		LastError: record.LastError,
		BotIDs:    []string{},
	}
	if tools, err := service.options.Store.ConnectionTools(ctx, record.ID); err == nil {
		connection.ToolCount = len(tools)
		for _, tool := range tools {
			if tool.Changed {
				connection.ChangedTools++
			}
		}
	}
	if botIDs, err := service.options.Store.ConnectionBots(ctx, record.ID); err == nil {
		connection.BotIDs = botIDs
	}
	return connection
}

func (service *Service) Add(ctx context.Context, request api.ConnectRequest) (api.ConnectResponse, error) {
	check, err := service.Check(ctx, request.URL)
	if err != nil {
		return api.ConnectResponse{}, err
	}
	ownerID := member.CurrentID(ctx)
	if _, err := service.options.Store.ConnectionByURL(ctx, ownerID, check.URL); err == nil {
		return api.ConnectResponse{}, problem.New("That server is already connected.")
	}
	draft := connectionDraft{ownerID: ownerID, url: check.URL, title: check.Title, icon: check.Icon}
	return service.connect(ctx, draft, check.AuthKind, request.Origin, nil)
}

func (service *Service) connect(ctx context.Context, draft connectionDraft, authKind api.ConnectionAuthKind, origin string, onConnected func(context.Context, store.Connection)) (api.ConnectResponse, error) {
	if authKind == api.ConnectionAuthOAuth {
		return service.startSignIn(signInRequest{draft: draft, origin: origin, onConnected: onConnected})
	}
	connection, err := service.connectOpen(ctx, draft)
	if err != nil {
		return api.ConnectResponse{}, err
	}
	if onConnected != nil {
		onConnected(ctx, connection)
	}
	summary := service.summary(ctx, connection)
	return api.ConnectResponse{Connection: &summary}, nil
}

func (service *Service) connectOpen(ctx context.Context, draft connectionDraft) (store.Connection, error) {
	transport := &mcp.StreamableClientTransport{Endpoint: draft.url, HTTPClient: service.httpClient, DisableStandaloneSSE: true, MaxRetries: 1}
	reference := &connectionReference{id: draft.existingID}
	connectContext, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	session, err := service.connectTransport(connectContext, reference, transport)
	if err != nil {
		return store.Connection{}, connectFailure(err)
	}
	connection, err := service.saveConnection(ctx, draft, api.ConnectionAuthNone, nil, session)
	if err != nil {
		session.Close()
		return store.Connection{}, err
	}
	reference.set(connection.ID)
	service.pool.adopt(connection.ID, session)
	return connection, nil
}

func connectFailure(err error) error {
	message := err.Error()
	if strings.Contains(message, http.StatusText(http.StatusUnauthorized)) || strings.Contains(message, http.StatusText(http.StatusForbidden)) {
		return errNotSeamless
	}
	if errors.Is(err, errPrivateAddress) {
		return problem.New("That server is on a private network, which miko does not connect to.")
	}
	return problem.New("miko could not connect to that server.")
}

func (service *Service) saveSignedIn(ctx context.Context, draft connectionDraft, captured *oauthCredentials, session *mcp.ClientSession) (store.Connection, error) {
	if captured == nil {
		return store.Connection{}, errors.New("the server signed in without giving a token")
	}
	captured.RevocationURL = service.revocationURL(ctx, draft.url)
	return service.saveConnection(ctx, draft, api.ConnectionAuthOAuth, &credentials{OAuth: captured}, session)
}

func (service *Service) saveConnection(ctx context.Context, draft connectionDraft, authKind api.ConnectionAuthKind, saved *credentials, session *mcp.ClientSession) (store.Connection, error) {
	draft = service.improveDraft(ctx, draft, session)
	var sealed []byte
	if saved != nil {
		var err error
		if sealed, err = service.sealCredentials(*saved); err != nil {
			return store.Connection{}, err
		}
	}
	connection, err := service.storeConnection(ctx, draft, authKind, sealed)
	if err != nil {
		return store.Connection{}, err
	}
	if err := service.syncTools(ctx, connection, session); err != nil {
		connection.Status = string(api.ConnectionError)
		connection.LastError = "Could not list its tools."
		service.options.Store.UpdateConnection(ctx, connection)
	}
	service.publishConnections()
	return connection, nil
}

func (service *Service) improveDraft(ctx context.Context, draft connectionDraft, session *mcp.ClientSession) connectionDraft {
	result := session.InitializeResult()
	if result == nil || result.ServerInfo == nil {
		return draft
	}
	info := result.ServerInfo
	if title := strings.TrimSpace(info.Title); title != "" && len([]rune(title)) <= 60 {
		draft.title = title
	} else if draft.title == domainOf(draft.url) {
		draft.title = nameFromDomain(draft.title)
	}
	if strings.HasPrefix(info.WebsiteURL, "https://") && len(info.WebsiteURL) <= 2048 {
		draft.website = info.WebsiteURL
	}
	if draft.icon == "" && len(info.Icons) > 0 {
		iconContext, cancel := context.WithTimeout(ctx, checkTimeout)
		defer cancel()
		for _, icon := range info.Icons {
			if draft.icon = service.iconFromSource(iconContext, icon.Source, icon.MIMEType); draft.icon != "" {
				break
			}
		}
	}
	return draft
}

func (service *Service) storeConnection(ctx context.Context, draft connectionDraft, authKind api.ConnectionAuthKind, sealed []byte) (store.Connection, error) {
	now := service.options.Now()
	if draft.existingID != "" {
		connection, err := service.options.Store.Connection(ctx, draft.existingID)
		if err != nil {
			return store.Connection{}, err
		}
		connection.AuthKind = string(authKind)
		connection.Title = draft.title
		connection.Status, connection.LastError, connection.UpdatedAt = string(api.ConnectionConnected), "", now
		if draft.icon != "" {
			connection.Icon = draft.icon
		}
		if draft.website != "" {
			connection.Website = draft.website
		}
		if err := service.options.Store.UpdateConnection(ctx, connection); err != nil {
			return store.Connection{}, err
		}
		if sealed != nil {
			return connection, service.options.Store.SaveConnectionSecret(ctx, connection.ID, sealed)
		}
		return connection, nil
	}
	name, err := service.uniqueName(ctx, draft.ownerID, draft.title, draft.url)
	if err != nil {
		return store.Connection{}, err
	}
	connection := store.Connection{
		ID: newID(), OwnerID: draft.ownerID, Name: name, Title: draft.title, URL: draft.url, Icon: draft.icon, Website: draft.website,
		AuthKind: string(authKind), Status: string(api.ConnectionConnected),
		CreatedAt: now, UpdatedAt: now,
	}
	return connection, service.options.Store.CreateConnection(ctx, connection, sealed)
}

func (service *Service) uniqueName(ctx context.Context, ownerID string, title string, serverURL string) (string, error) {
	base := slug(title)
	if base == "" {
		base = slug(domainOf(serverURL))
	}
	if base == "" {
		base = "server"
	}
	for attempt := 1; attempt < 100; attempt++ {
		candidate := base
		if attempt > 1 {
			candidate = fmt.Sprintf("%s-%d", base, attempt)
		}
		_, err := service.options.Store.ConnectionByName(ctx, ownerID, candidate)
		if errors.Is(err, store.ErrNotFound) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
	return base + "-" + newID()[:4], nil
}

func slug(text string) string {
	name := strings.Trim(nameBreaks.ReplaceAllString(strings.ToLower(text), "-"), "-")
	if len(name) > maxNameLength {
		name = strings.TrimRight(name[:maxNameLength], "-")
	}
	return name
}

func (service *Service) Remove(ctx context.Context, id string) error {
	connection, err := service.owned(ctx, id)
	if err != nil {
		return err
	}
	return service.remove(ctx, connection)
}

func (service *Service) remove(ctx context.Context, connection store.Connection) error {
	id := connection.ID
	botIDs, _ := service.options.Store.ConnectionBots(ctx, id)
	service.pool.close(id)
	if connection.AuthKind == string(api.ConnectionAuthOAuth) {
		service.revoke(ctx, id)
	}
	if err := service.options.Store.DeleteConnection(ctx, id); err != nil {
		return err
	}
	service.publishConnections()
	for _, botID := range botIDs {
		service.botChanged(ctx, botID, "")
	}
	return nil
}

func (service *Service) Reconnect(ctx context.Context, id string, request api.ReconnectRequest) (api.ConnectResponse, error) {
	connection, err := service.owned(ctx, id)
	if err != nil {
		return api.ConnectResponse{}, err
	}
	service.pool.close(id)
	draft := connectionDraft{existingID: id, ownerID: connection.OwnerID, url: connection.URL, title: connection.Title, icon: connection.Icon}
	return service.connect(ctx, draft, api.ConnectionAuthKind(connection.AuthKind), request.Origin, nil)
}

func (service *Service) SetToolRule(ctx context.Context, id string, tool string, rule api.ToolRule) error {
	if rule != api.ToolAsk && rule != api.ToolAllow && rule != api.ToolBlock {
		return problem.New("A tool rule is ask, allow or block.")
	}
	if _, err := service.owned(ctx, id); err != nil {
		return err
	}
	if err := service.options.Store.SetConnectionToolRule(ctx, id, tool, string(rule)); err != nil {
		return err
	}
	service.publishConnections()
	return nil
}

func (service *Service) Grant(ctx context.Context, id string, botID string) error {
	if _, err := service.owned(ctx, id); err != nil {
		return err
	}
	if _, err := service.requireOwnBot(ctx, botID); err != nil {
		return err
	}
	if err := service.options.Store.GrantConnection(ctx, botID, id); err != nil {
		return err
	}
	service.publishConnections()
	service.botChanged(ctx, botID, "")
	return nil
}

func (service *Service) Revoke(ctx context.Context, id string, botID string) error {
	if _, err := service.owned(ctx, id); err != nil {
		return err
	}
	if err := service.options.Store.RevokeConnection(ctx, botID, id); err != nil {
		return err
	}
	service.publishConnections()
	service.botChanged(ctx, botID, "")
	return nil
}

func (service *Service) revoke(ctx context.Context, id string) {
	saved, err := service.credentialsOf(ctx, id)
	if err != nil || saved.OAuth == nil || saved.OAuth.RevocationURL == "" || saved.OAuth.Token == nil {
		return
	}
	token := saved.OAuth.Token.RefreshToken
	if token == "" {
		token = saved.OAuth.Token.AccessToken
	}
	revokeContext, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	form := strings.NewReader("token=" + url.QueryEscape(token) + "&client_id=" + url.QueryEscape(saved.OAuth.ClientID))
	request, err := http.NewRequestWithContext(revokeContext, http.MethodPost, saved.OAuth.RevocationURL, form)
	if err != nil {
		return
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if saved.OAuth.ClientSecret != "" {
		request.SetBasicAuth(saved.OAuth.ClientID, saved.OAuth.ClientSecret)
	}
	if response, err := service.httpClient.Do(request); err == nil {
		response.Body.Close()
	}
}
