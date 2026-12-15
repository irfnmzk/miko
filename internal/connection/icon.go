package connection

import (
	"context"
	"encoding/base64"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	maxIconBytes = 64 << 10
	maxPageBytes = 512 << 10
)

var iconTypes = map[string]bool{
	"image/png":                true,
	"image/x-icon":             true,
	"image/vnd.microsoft.icon": true,
	"image/svg+xml":            true,
	"image/webp":               true,
}

var (
	linkTagPattern   = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	attributePattern = regexp.MustCompile(`(?is)\b(rel|href)\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
)

func (service *Service) findIcon(ctx context.Context, icons []mcp.Icon, serverURL *url.URL) string {
	for _, icon := range icons {
		if dataURL := service.iconFromSource(ctx, icon.Source, icon.MIMEType); dataURL != "" {
			return dataURL
		}
	}
	for _, site := range siteCandidates(serverURL) {
		if dataURL := service.favicon(ctx, site); dataURL != "" {
			return dataURL
		}
	}
	return ""
}

func (service *Service) iconFromSource(ctx context.Context, source string, declaredType string) string {
	if strings.HasPrefix(source, "data:") {
		return checkedDataURL(source)
	}
	if !strings.HasPrefix(source, "https://") {
		return ""
	}
	return service.downloadIcon(ctx, source, declaredType)
}

func checkedDataURL(source string) string {
	header, encoded, found := strings.Cut(strings.TrimPrefix(source, "data:"), ",")
	mediaType, isBase64 := strings.CutSuffix(header, ";base64")
	if !found || !isBase64 || !iconTypes[mediaType] {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(decoded) > maxIconBytes {
		return ""
	}
	return source
}

func siteCandidates(serverURL *url.URL) []*url.URL {
	host := serverURL.Host
	candidates := []*url.URL{}
	if labels := strings.Split(serverURL.Hostname(), "."); len(labels) > 2 && !isAddress(serverURL.Hostname()) {
		parent := strings.Join(labels[1:], ".")
		if port := serverURL.Port(); port != "" {
			parent += ":" + port
		}
		candidates = append(candidates, &url.URL{Scheme: serverURL.Scheme, Host: parent, Path: "/"})
	}
	return append(candidates, &url.URL{Scheme: serverURL.Scheme, Host: host, Path: "/"})
}

func isAddress(host string) bool {
	_, err := netip.ParseAddr(host)
	return err == nil
}

func (service *Service) favicon(ctx context.Context, site *url.URL) string {
	for _, href := range service.declaredIcons(ctx, site) {
		if dataURL := service.downloadIcon(ctx, href, ""); dataURL != "" {
			return dataURL
		}
	}
	return service.downloadIcon(ctx, site.ResolveReference(&url.URL{Path: "/favicon.ico"}).String(), "")
}

func (service *Service) declaredIcons(ctx context.Context, site *url.URL) []string {
	page, finalURL := service.download(ctx, site.String(), maxPageBytes)
	if page == nil {
		return nil
	}
	hrefs := []string{}
	for _, tag := range linkTagPattern.FindAllString(string(page), -1) {
		rel, href := linkAttributes(tag)
		if !strings.Contains(rel, "icon") || href == "" {
			continue
		}
		resolved, err := finalURL.Parse(href)
		if err == nil && (resolved.Scheme == "https" || resolved.Scheme == site.Scheme) {
			hrefs = append(hrefs, resolved.String())
		}
	}
	return hrefs
}

func linkAttributes(tag string) (string, string) {
	var rel, href string
	for _, match := range attributePattern.FindAllStringSubmatch(tag, -1) {
		value := strings.Trim(match[2], `"'`)
		switch strings.ToLower(match[1]) {
		case "rel":
			rel = strings.ToLower(value)
		case "href":
			href = value
		}
	}
	return rel, href
}

func (service *Service) downloadIcon(ctx context.Context, source string, declaredType string) string {
	body, finalURL := service.download(ctx, source, maxIconBytes+1)
	if body == nil || len(body) > maxIconBytes {
		return ""
	}
	mediaType := iconType(declaredType, http.DetectContentType(body), finalURL)
	if mediaType == "" {
		return ""
	}
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(body)
}

func iconType(declared string, sniffed string, source *url.URL) string {
	for _, candidate := range []string{declared, sniffed} {
		mediaType, _, _ := mime.ParseMediaType(candidate)
		if iconTypes[mediaType] {
			return mediaType
		}
	}
	if strings.HasSuffix(strings.ToLower(source.Path), ".svg") && strings.Contains(sniffed, "text/") {
		return "image/svg+xml"
	}
	if strings.HasSuffix(strings.ToLower(source.Path), ".ico") {
		return "image/x-icon"
	}
	return ""
}

func (service *Service) download(ctx context.Context, source string, limit int64) ([]byte, *url.URL) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, nil
	}
	response, err := service.httpClient.Do(request)
	if err != nil {
		return nil, nil
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, nil
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit))
	if err != nil {
		return nil, nil
	}
	return body, response.Request.URL
}
