package pcbrowser

import (
	"context"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/api"
)

var virtualKeyCodes = map[string]int{
	"Backspace": 8, "Tab": 9, "Enter": 13, "Shift": 16, "Control": 17, "Alt": 18, "Escape": 27, " ": 32,
	"PageUp": 33, "PageDown": 34, "End": 35, "Home": 36,
	"ArrowLeft": 37, "ArrowUp": 38, "ArrowRight": 39, "ArrowDown": 40, "Delete": 46, "Meta": 91,
}

func (viewing *session) apply(ctx context.Context, input api.BrowserInput) {
	switch input.Type {
	case api.BrowserInputSelectTab:
		viewing.activate(ctx, input.TabID)
	case api.BrowserInputNewTab:
		viewing.browser.Call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank"}, nil)
	case api.BrowserInputCloseTab:
		viewing.browser.Call(ctx, "", "Target.closeTarget", map[string]any{"targetId": input.TabID}, nil)
	default:
		viewing.applyToPage(ctx, viewing.activeSession(), input)
	}
}

func (viewing *session) applyToPage(ctx context.Context, sessionID string, input api.BrowserInput) {
	if sessionID == "" {
		return
	}
	method, params, found := pageCall(input)
	if found {
		viewing.browser.Call(ctx, sessionID, method, params, nil)
		return
	}
	switch input.Type {
	case api.BrowserInputBack:
		viewing.goThroughHistory(ctx, sessionID, -1)
	case api.BrowserInputForward:
		viewing.goThroughHistory(ctx, sessionID, 1)
	}
}

func pageCall(input api.BrowserInput) (string, map[string]any, bool) {
	switch input.Type {
	case api.BrowserInputMouse:
		return "Input.dispatchMouseEvent", map[string]any{
			"type": input.Event, "x": input.X, "y": input.Y, "button": mouseButton(input.Button),
			"clickCount": input.ClickCount, "modifiers": input.Modifiers,
		}, true
	case api.BrowserInputWheel:
		return "Input.dispatchMouseEvent", map[string]any{
			"type": "mouseWheel", "x": input.X, "y": input.Y, "deltaX": input.DeltaX, "deltaY": input.DeltaY,
		}, true
	case api.BrowserInputKey:
		return "Input.dispatchKeyEvent", keyEvent(input), true
	case api.BrowserInputText:
		return "Input.insertText", map[string]any{"text": input.Text}, true
	case api.BrowserInputNavigate:
		return "Page.navigate", map[string]any{"url": Address(input.URL)}, true
	case api.BrowserInputReload:
		return "Page.reload", map[string]any{}, true
	}
	return "", nil, false
}

func mouseButton(button string) string {
	switch button {
	case "left", "middle", "right":
		return button
	}
	return "none"
}

func keyEvent(input api.BrowserInput) map[string]any {
	kind := "keyUp"
	if input.Event == "keyDown" {
		kind = "rawKeyDown"
		if input.Text != "" {
			kind = "keyDown"
		}
	}
	event := map[string]any{"type": kind, "key": input.Key, "code": input.Code, "modifiers": input.Modifiers}
	if code := virtualKeyCode(input.Key); code != 0 {
		event["windowsVirtualKeyCode"] = code
		event["nativeVirtualKeyCode"] = code
	}
	if kind == "keyDown" {
		event["text"] = input.Text
		event["unmodifiedText"] = input.Text
	}
	return event
}

func virtualKeyCode(key string) int {
	if code, known := virtualKeyCodes[key]; known {
		return code
	}
	if utf8.RuneCountInString(key) != 1 {
		return 0
	}
	letter, _ := utf8.DecodeRuneInString(strings.ToUpper(key))
	if (letter >= 'A' && letter <= 'Z') || (letter >= '0' && letter <= '9') {
		return int(letter)
	}
	return 0
}

func Address(typed string) string {
	trimmed := strings.TrimSpace(typed)
	if trimmed == "" {
		return "about:blank"
	}
	if strings.Contains(trimmed, "://") || strings.HasPrefix(trimmed, "about:") {
		return trimmed
	}
	if strings.Contains(trimmed, " ") || !strings.Contains(trimmed, ".") {
		return "https://duckduckgo.com/?q=" + url.QueryEscape(trimmed)
	}
	return "https://" + trimmed
}

func (viewing *session) goThroughHistory(ctx context.Context, sessionID string, step int) {
	var history struct {
		Current int `json:"currentIndex"`
		Entries []struct {
			ID int `json:"id"`
		} `json:"entries"`
	}
	if viewing.browser.Call(ctx, sessionID, "Page.getNavigationHistory", nil, &history) != nil {
		return
	}
	target := history.Current + step
	if target < 0 || target >= len(history.Entries) {
		return
	}
	viewing.browser.Call(ctx, sessionID, "Page.navigateToHistoryEntry", map[string]any{"entryId": history.Entries[target].ID}, nil)
}
