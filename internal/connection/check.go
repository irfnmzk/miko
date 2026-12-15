package connection

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

const maxCheckResponseBytes = 256 << 10

var initializeRequest = []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"miko","version":"0.1.0"}}}`)

type serverInfo struct {
	Title string
	Name  string
	Icons []mcp.Icon
}

func (service *Service) Check(ctx context.Context, rawURL string) (api.ServerCheck, error) {
	return service.checkNamed(ctx, rawURL, "")
}

func (service *Service) checkNamed(ctx context.Context, rawURL string, givenName string) (api.ServerCheck, error) {
	serverURL, err := checkServerURL(rawURL, service.options.AllowLocal)
	if err != nil {
		return api.ServerCheck{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	authKind, info, err := service.detectServer(ctx, serverURL)
	if err != nil {
		return api.ServerCheck{}, err
	}
	check := api.ServerCheck{URL: serverURL.String(), Domain: serverURL.Hostname(), AuthKind: authKind}
	check.Title = displayTitle(firstNonEmpty(info.Title, givenName, info.Name), serverURL.Hostname())
	check.Icon = service.findIcon(ctx, info.Icons, serverURL)
	return check, nil
}

func (service *Service) detectServer(ctx context.Context, serverURL *url.URL) (api.ConnectionAuthKind, serverInfo, error) {
	response, err := service.postInitialize(ctx, serverURL.String())
	if err != nil {
		return "", serverInfo{}, unreachable(err)
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return service.detectAuth(ctx, serverURL, response)
	case response.StatusCode >= 200 && response.StatusCode < 300:
		info, err := readServerInfo(response)
		if err != nil {
			return "", serverInfo{}, problem.New("That URL did not answer like an MCP server.")
		}
		return service.detectOpenServer(ctx, serverURL, info)
	}
	return "", serverInfo{}, problem.New(fmt.Sprintf("That URL did not answer like an MCP server (HTTP %d).", response.StatusCode))
}

func unreachable(err error) error {
	if errors.Is(err, errPrivateAddress) {
		return problem.New("That server is on a private network, which miko does not connect to.")
	}
	return problem.New("miko could not reach that server.")
}

func (service *Service) postInitialize(ctx context.Context, serverURL string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL, bytes.NewReader(initializeRequest))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	return service.httpClient.Do(request)
}

const ComposioURL = "https://connect.composio.dev/mcp"

var errNotSeamless = problem.New("This server can't connect seamlessly: it needs a key or an app registration made by hand. Composio (" + ComposioURL + ") can connect most such apps, like Gmail, Microsoft 365 and GitHub, instead.")

func (service *Service) detectOpenServer(ctx context.Context, serverURL *url.URL, info serverInfo) (api.ConnectionAuthKind, serverInfo, error) {
	metadata := service.protectedResourceMetadata(ctx, serverURL, nil)
	if metadata == nil {
		return api.ConnectionAuthNone, info, nil
	}
	authServer := service.authServerMetadata(ctx, metadata)
	if authServer == nil || authServer.RegistrationEndpoint == "" {
		return "", serverInfo{}, errNotSeamless
	}
	return api.ConnectionAuthOAuth, info, nil
}

func (service *Service) detectAuth(ctx context.Context, serverURL *url.URL, response *http.Response) (api.ConnectionAuthKind, serverInfo, error) {
	metadata := service.protectedResourceMetadata(ctx, serverURL, response.Header.Values("WWW-Authenticate"))
	if metadata == nil {
		return "", serverInfo{}, errNotSeamless
	}
	authServer := service.authServerMetadata(ctx, metadata)
	if authServer == nil || authServer.RegistrationEndpoint == "" {
		return "", serverInfo{}, errNotSeamless
	}
	return api.ConnectionAuthOAuth, serverInfo{Title: metadata.ResourceName}, nil
}

func (service *Service) authServerMetadata(ctx context.Context, metadata *oauthex.ProtectedResourceMetadata) *oauthex.AuthServerMeta {
	issuer := strings.TrimSuffix(metadata.AuthorizationServers[0], "/")
	parsed, err := url.Parse(issuer)
	if err != nil {
		return nil
	}
	for _, metadataURL := range authServerMetadataURLs(parsed) {
		authServer, err := oauthex.GetAuthServerMeta(ctx, metadataURL, issuer, service.httpClient)
		if err == nil && authServer != nil {
			return authServer
		}
	}
	return nil
}

func authServerMetadataURLs(issuer *url.URL) []string {
	root := issuer.Scheme + "://" + issuer.Host
	path := strings.TrimSuffix(issuer.Path, "/")
	if path == "" {
		return []string{root + "/.well-known/oauth-authorization-server", root + "/.well-known/openid-configuration"}
	}
	return []string{
		root + "/.well-known/oauth-authorization-server" + path,
		root + "/.well-known/openid-configuration" + path,
		root + path + "/.well-known/openid-configuration",
	}
}

func (service *Service) protectedResourceMetadata(ctx context.Context, serverURL *url.URL, challenges []string) *oauthex.ProtectedResourceMetadata {
	for _, metadataURL := range metadataCandidates(serverURL, challenges) {
		metadata, err := oauthex.GetProtectedResourceMetadata(ctx, metadataURL, serverURL.String(), service.httpClient)
		if err == nil && metadata != nil && len(metadata.AuthorizationServers) > 0 {
			return metadata
		}
	}
	return nil
}

func metadataCandidates(serverURL *url.URL, challenges []string) []string {
	candidates := []string{}
	parsed, err := oauthex.ParseWWWAuthenticate(challenges)
	if err == nil {
		for _, challenge := range parsed {
			if metadataURL := challenge.Params["resource_metadata"]; metadataURL != "" {
				candidates = append(candidates, metadataURL)
			}
		}
	}
	root := serverURL.Scheme + "://" + serverURL.Host + "/.well-known/oauth-protected-resource"
	if path := strings.TrimSuffix(serverURL.Path, "/"); path != "" {
		candidates = append(candidates, root+path)
	}
	return append(candidates, root)
}

func readServerInfo(response *http.Response) (serverInfo, error) {
	body, err := io.ReadAll(io.LimitReader(response.Body, maxCheckResponseBytes))
	if err != nil {
		return serverInfo{}, err
	}
	message := body
	if strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		message = firstEventData(body)
	}
	var decoded struct {
		Result *struct {
			ServerInfo mcp.Implementation `json:"serverInfo"`
		} `json:"result"`
	}
	if err := json.Unmarshal(message, &decoded); err != nil || decoded.Result == nil {
		return serverInfo{}, errors.New("no initialize result")
	}
	implementation := decoded.Result.ServerInfo
	return serverInfo{Title: implementation.Title, Name: implementation.Name, Icons: implementation.Icons}, nil
}

func firstEventData(body []byte) []byte {
	scanner := bufio.NewScanner(bytes.NewReader(body))
	scanner.Buffer(make([]byte, 0, 64<<10), maxCheckResponseBytes)
	for scanner.Scan() {
		if data, found := strings.CutPrefix(scanner.Text(), "data:"); found {
			return []byte(strings.TrimSpace(data))
		}
	}
	return nil
}

func firstNonEmpty(candidates ...string) string {
	for _, candidate := range candidates {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func displayTitle(title string, domain string) string {
	title = strings.TrimSpace(title)
	if title == "" || len([]rune(title)) > 60 {
		return nameFromDomain(domain)
	}
	return title
}

func nameFromDomain(domain string) string {
	labels := strings.Split(domain, ".")
	if len(labels) < 2 || isAddress(domain) {
		return domain
	}
	name := labels[len(labels)-2]
	if len(name) <= 3 && len(labels) >= 3 {
		name = labels[len(labels)-3]
	}
	if name == "" {
		return domain
	}
	return strings.ToUpper(name[:1]) + name[1:]
}
