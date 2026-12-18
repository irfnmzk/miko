package desktop

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	modeLocal  = "local"
	modeServer = "server"
)

var errNotAPairingLink = errors.New("paste the whole pairing link from the server, starting with http:// or https://")

func chosenMode(saved savedSettings, home string) string {
	if saved.Mode == modeLocal || (saved.Mode == modeServer && saved.Server != "") {
		return saved.Mode
	}
	if hasLocalWorkspace(home) {
		return modeLocal
	}
	return ""
}

func hasLocalWorkspace(home string) bool {
	_, err := os.Stat(filepath.Join(home, "miko.db"))
	return err == nil
}

func serverOfLink(link string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(link))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errNotAPairingLink
	}
	if !strings.HasPrefix(parsed.Fragment, "code=") {
		return "", errNotAPairingLink
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

func pageOf(pageURL string, origin string) bool {
	return origin != "" && strings.HasPrefix(pageURL, origin+"/")
}
