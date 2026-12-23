package server

import (
	"net"
	"net/http"
	"net/url"
	"strings"
)

var loopbackHosts = []string{"localhost", "127.0.0.1", "::1"}

type guard struct {
	allowedHosts map[string]bool
	sharedHosts  func() []string
	next         http.Handler
}

func noHosts() []string {
	return nil
}

func newGuard(listenAddress string, extraHosts []string, next http.Handler, sharedHosts func() []string) http.Handler {
	allowed := map[string]bool{}
	for _, host := range loopbackHosts {
		allowed[host] = true
	}
	for _, host := range extraHosts {
		if name := hostname(strings.TrimSpace(host)); name != "" {
			allowed[name] = true
		}
	}
	if host, _, err := net.SplitHostPort(listenAddress); err == nil && host != "" && host != "0.0.0.0" && host != "::" {
		allowed[strings.ToLower(host)] = true
	}
	return &guard{allowedHosts: allowed, sharedHosts: sharedHosts, next: next}
}

func (guard *guard) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if !guard.allows(hostname(request.Host)) {
		http.Error(writer, "unknown host", http.StatusMisdirectedRequest)
		return
	}
	if changesState(request) && !sameOrigin(request) {
		http.Error(writer, "cross-origin request refused", http.StatusForbidden)
		return
	}
	guard.next.ServeHTTP(writer, request)
}

func changesState(request *http.Request) bool {
	switch request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}

func sameOrigin(request *http.Request) bool {
	origin := request.Header.Get("Origin")
	if origin == "" {
		site := request.Header.Get("Sec-Fetch-Site")
		return site == "" || site == "same-origin" || site == "none"
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	return strings.EqualFold(parsed.Host, request.Host)
}

func hostname(hostAndPort string) string {
	if host, _, err := net.SplitHostPort(hostAndPort); err == nil {
		return strings.ToLower(strings.Trim(host, "[]"))
	}
	return strings.ToLower(strings.Trim(hostAndPort, "[]"))
}

func (guard *guard) allows(host string) bool {
	if guard.allowedHosts[host] {
		return true
	}
	for _, shared := range guard.sharedHosts() {
		if shared != "" && strings.EqualFold(shared, host) {
			return true
		}
	}
	return false
}
