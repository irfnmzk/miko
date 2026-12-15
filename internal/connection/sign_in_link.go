package connection

import (
	"errors"
	"net/url"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

const (
	maxServiceLength = 40
	maxLinkLength    = 4096
)

func CheckSignInLink(rawURL string, service string, reason string) (api.SignInLink, error) {
	service, reason = strings.TrimSpace(service), strings.TrimSpace(reason)
	if service == "" || len([]rune(service)) > maxServiceLength {
		return api.SignInLink{}, errors.New("name the app in a few words, like Gmail")
	}
	if len([]rune(reason)) > maxReasonLength {
		return api.SignInLink{}, errors.New("keep the reason to one short line")
	}
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || len(rawURL) > maxLinkLength {
		return api.SignInLink{}, errors.New("the sign-in link must be a plain https URL")
	}
	return api.SignInLink{Service: service, URL: parsed.String(), Domain: parsed.Hostname(), Reason: reason}, nil
}
