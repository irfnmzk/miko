package desktop

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type windowAction string

const (
	windowMessagePrefix               = "miko:window:"
	actionMinimise       windowAction = "minimise"
	actionToggleMaximise windowAction = "toggle-maximise"
	actionClose          windowAction = "close"
	actionReportState    windowAction = "report-state"
	actionLeaveServer    windowAction = "leave-server"
	actionSwitch         windowAction = "switch"
	actionForget         windowAction = "forget"
	actionRegisterPC     windowAction = "register-pc"
	actionOpenURL        windowAction = "open-url"
	actionAddServer      windowAction = "add-server"
	actionInstallUpdate  windowAction = "install-update"
	actionNotify         windowAction = "notify"
	localTarget                       = "local"
	windowStateEvent                  = "miko:window-state"
	windowKeyEvent                    = "miko:window-key"
	deviceStateEvent                  = "miko:device-state"
	openPathEvent                     = "miko:open-path"
)

func newWindowKey() (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("make window key: %w", err)
	}
	return hex.EncodeToString(random), nil
}

type windowRequest struct {
	action windowAction
	target string
}

func parseWindowMessage(message string, key string) (windowRequest, bool) {
	rest, found := strings.CutPrefix(message, windowMessagePrefix)
	if !found {
		return windowRequest{}, false
	}
	sentKey, request, found := strings.Cut(rest, ":")
	if !found || subtle.ConstantTimeCompare([]byte(sentKey), []byte(key)) != 1 {
		return windowRequest{}, false
	}
	name, target, hasTarget := strings.Cut(request, ":")
	action := windowAction(name)
	switch action {
	case actionMinimise, actionToggleMaximise, actionClose, actionReportState, actionLeaveServer, actionAddServer, actionInstallUpdate:
		return windowRequest{action: action}, !hasTarget
	case actionSwitch, actionForget, actionRegisterPC:
		return windowRequest{action: action, target: target}, hasTarget && target != ""
	case actionOpenURL:
		return windowRequest{action: action, target: target}, hasTarget && isWebAddress(target)
	case actionNotify:
		_, readable := readDesktopNotice(target)
		return windowRequest{action: action, target: target}, hasTarget && readable
	}
	return windowRequest{}, false
}

func isWebAddress(address string) bool {
	parsed, err := url.Parse(address)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func windowKeyScript(key string) string {
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { key: %q } }));", windowKeyEvent, key)
}

func windowStateScript(maximised bool) string {
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { maximised: %t } }));", windowStateEvent, maximised)
}

type deviceState struct {
	Mode       string           `json:"mode"`
	Server     string           `json:"server"`
	Servers    []string         `json:"servers"`
	AppVersion string           `json:"appVersion,omitempty"`
	Update     *availableUpdate `json:"update,omitempty"`
	PCs        []string         `json:"pcs"`
}

func deviceStateScript(state deviceState) string {
	encoded, _ := json.Marshal(state)
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: %s }));", deviceStateEvent, encoded)
}

type desktopNotice struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

func readDesktopNotice(target string) (desktopNotice, bool) {
	var notice desktopNotice
	if err := json.Unmarshal([]byte(target), &notice); err != nil {
		return desktopNotice{}, false
	}
	return notice, notice.Title != "" && isMikoPath(notice.URL)
}

func isMikoPath(path string) bool {
	return strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") && !strings.Contains(path, "\\")
}

func openPathScript(path string) string {
	encoded, _ := json.Marshal(path)
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { path: %s } }));", openPathEvent, encoded)
}

func loadPathScript(path string) string {
	encoded, _ := json.Marshal(path)
	return fmt.Sprintf("window.location.assign(%s);", encoded)
}
