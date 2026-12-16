package login

import (
	"net/url"
	"strings"
)

func siteHost(site string) string {
	parsed, err := url.Parse(site)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
}

func onSite(pageURL string, host string) bool {
	parsed, err := url.Parse(pageURL)
	if err != nil || host == "" {
		return false
	}
	if parsed.Scheme != "https" && parsed.Hostname() != "localhost" {
		return false
	}
	pageHost := strings.ToLower(parsed.Hostname())
	return pageHost == host || strings.HasSuffix(pageHost, "."+host)
}
