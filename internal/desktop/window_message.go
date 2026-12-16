package desktop

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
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
	actionDeviceOn       windowAction = "device-on"
	actionDeviceOff      windowAction = "device-off"
	actionLeaveServer    windowAction = "leave-server"
	windowStateEvent                  = "miko:window-state"
	windowKeyEvent                    = "miko:window-key"
	deviceStateEvent                  = "miko:device-state"
)

func newWindowKey() (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("make window key: %w", err)
	}
	return hex.EncodeToString(random), nil
}

func parseWindowMessage(message string, key string) (windowAction, string, bool) {
	rest, found := strings.CutPrefix(message, windowMessagePrefix)
	if !found {
		return "", "", false
	}
	sentKey, request, found := strings.Cut(rest, ":")
	if !found || subtle.ConstantTimeCompare([]byte(sentKey), []byte(key)) != 1 {
		return "", "", false
	}
	name, payload, _ := strings.Cut(request, ":")
	action := windowAction(name)
	switch action {
	case actionMinimise, actionToggleMaximise, actionClose, actionReportState, actionDeviceOff, actionLeaveServer:
		return action, "", payload == ""
	case actionDeviceOn:
		return action, payload, payload != ""
	}
	return "", "", false
}

func windowKeyScript(key string) string {
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { key: %q } }));", windowKeyEvent, key)
}

func windowStateScript(maximised bool) string {
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: { maximised: %t } }));", windowStateEvent, maximised)
}

func deviceStateScript(state deviceState) string {
	encoded, _ := json.Marshal(state)
	return fmt.Sprintf("window.dispatchEvent(new CustomEvent(%q, { detail: %s }));", deviceStateEvent, encoded)
}
