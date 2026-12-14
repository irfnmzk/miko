package desktop

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

type windowAction string

const (
	windowMessagePrefix               = "miko:window:"
	actionMinimise       windowAction = "minimise"
	actionToggleMaximise windowAction = "toggle-maximise"
	actionClose          windowAction = "close"
	actionReportState    windowAction = "report-state"
	windowStateEvent                  = "miko:window-state"
	windowKeyEvent                    = "miko:window-key"
)

func newWindowKey() (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("make window key: %w", err)
	}
	return hex.EncodeToString(random), nil
}

func parseWindowMessage(message string, key string) (windowAction, bool) {
	rest, found := strings.CutPrefix(message, windowMessagePrefix)
	if !found {
		return "", false
	}
	sentKey, name, found := strings.Cut(rest, ":")
	if !found || subtle.ConstantTimeCompare([]byte(sentKey), []byte(key)) != 1 {
		return "", false
	}
	action := windowAction(name)
	switch action {
	case actionMinimise, actionToggleMaximise, actionClose, actionReportState:
		return action, true
	}
	return "", false
}

func fromMikoPage(pageURL string, address string) bool {
	return strings.HasPrefix(pageURL, "http://"+address+"/")
}

func windowKeyScript(key string) string {
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { key: %q } }));", windowKeyEvent, key)
}

func windowStateScript(maximised bool) string {
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { maximised: %t } }));", windowStateEvent, maximised)
}
