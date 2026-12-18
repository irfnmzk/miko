package pcbrowser

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/irfnmzk/miko/internal/cdp"
)

const scrollStep = 100

var (
	ErrNoPage      = errors.New("the browser has no open page; open one with the browser command first")
	xdotoolKeys    = map[string]string{"return": "Enter", "enter": "Enter", "escape": "Escape", "tab": "Tab", "backspace": "Backspace", "delete": "Delete", "up": "ArrowUp", "down": "ArrowDown", "left": "ArrowLeft", "right": "ArrowRight", "home": "Home", "end": "End", "page_up": "PageUp", "prior": "PageUp", "page_down": "PageDown", "next": "PageDown", "space": " "}
	modifierBits   = map[string]int{"alt": 1, "ctrl": 2, "control": 2, "super": 4, "meta": 4, "cmd": 4, "shift": 8}
	mouseButtons   = map[string]string{"1": "left", "2": "middle", "3": "right"}
	scrollMovement = map[string][2]float64{"4": {0, -1}, "5": {0, 1}, "6": {-1, 0}, "7": {1, 0}}
)

func withPage(ctx context.Context, browser *cdp.Conn, use func(sessionID string) error) error {
	var listed struct {
		Targets []targetInfo `json:"targetInfos"`
	}
	if err := browser.Call(ctx, "", "Target.getTargets", nil, &listed); err != nil {
		return err
	}
	targetID := ""
	for _, info := range listed.Targets {
		if info.Type == "page" {
			targetID = info.TargetID
		}
	}
	if targetID == "" {
		return ErrNoPage
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := browser.Call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": targetID, "flatten": true}, &attached); err != nil {
		return err
	}
	defer browser.Call(context.WithoutCancel(ctx), "", "Target.detachFromTarget", map[string]any{"sessionId": attached.SessionID}, nil)
	return use(attached.SessionID)
}

func Screenshot(ctx context.Context, browser *cdp.Conn) ([]byte, error) {
	var picture []byte
	err := withPage(ctx, browser, func(sessionID string) error {
		var shot struct {
			Data string `json:"data"`
		}
		if err := browser.Call(ctx, sessionID, "Page.captureScreenshot", map[string]any{"format": "png"}, &shot); err != nil {
			return err
		}
		decoded, err := base64.StdEncoding.DecodeString(shot.Data)
		picture = decoded
		return err
	})
	return picture, err
}

func Act(ctx context.Context, browser *cdp.Conn, action []string) error {
	calls, err := actionCalls(action)
	if err != nil {
		return err
	}
	return withPage(ctx, browser, func(sessionID string) error {
		for _, call := range calls {
			if err := browser.Call(ctx, sessionID, call.method, call.params, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

type pageStep struct {
	method string
	params map[string]any
}

func actionCalls(action []string) ([]pageStep, error) {
	if len(action) == 0 {
		return nil, errors.New("no action")
	}
	arguments := action[1:]
	switch action[0] {
	case "click":
		return clickSteps(arguments)
	case "move":
		return pointSteps(arguments, func(x, y float64) []pageStep { return []pageStep{mouse("mouseMoved", x, y, "none", 0)} })
	case "drag":
		return dragSteps(arguments)
	case "type":
		if len(arguments) != 1 {
			return nil, errors.New("type needs text")
		}
		return []pageStep{{method: "Input.insertText", params: map[string]any{"text": arguments[0]}}}, nil
	case "key":
		if len(arguments) != 1 {
			return nil, errors.New("key needs keys")
		}
		return keySteps(arguments[0]), nil
	case "scroll":
		return scrollSteps(arguments)
	}
	return nil, fmt.Errorf("unknown action %q", action[0])
}

func mouse(kind string, x float64, y float64, button string, clicks int) pageStep {
	return pageStep{method: "Input.dispatchMouseEvent", params: map[string]any{"type": kind, "x": x, "y": y, "button": button, "clickCount": clicks}}
}

func numbers(arguments []string, count int) ([]float64, error) {
	if len(arguments) < count {
		return nil, fmt.Errorf("expected %d numbers", count)
	}
	parsed := make([]float64, count)
	for index := range count {
		value, err := strconv.ParseFloat(arguments[index], 64)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", arguments[index], err)
		}
		parsed[index] = value
	}
	return parsed, nil
}

func pointSteps(arguments []string, build func(x, y float64) []pageStep) ([]pageStep, error) {
	point, err := numbers(arguments, 2)
	if err != nil {
		return nil, err
	}
	return build(point[0], point[1]), nil
}

func clickSteps(arguments []string) ([]pageStep, error) {
	point, err := numbers(arguments, 2)
	if err != nil || len(arguments) < 4 {
		return nil, errors.New("click needs x, y, button and count")
	}
	button := mouseButtons[arguments[2]]
	count, _ := strconv.Atoi(arguments[3])
	steps := []pageStep{mouse("mouseMoved", point[0], point[1], "none", 0)}
	for click := 1; click <= max(count, 1); click++ {
		steps = append(steps, mouse("mousePressed", point[0], point[1], button, click), mouse("mouseReleased", point[0], point[1], button, click))
	}
	return steps, nil
}

func dragSteps(arguments []string) ([]pageStep, error) {
	points, err := numbers(arguments, 4)
	if err != nil {
		return nil, err
	}
	return []pageStep{
		mouse("mouseMoved", points[0], points[1], "none", 0),
		mouse("mousePressed", points[0], points[1], "left", 1),
		mouse("mouseMoved", points[2], points[3], "left", 0),
		mouse("mouseReleased", points[2], points[3], "left", 1),
	}, nil
}

func scrollSteps(arguments []string) ([]pageStep, error) {
	point, err := numbers(arguments, 2)
	if err != nil || len(arguments) < 4 {
		return nil, errors.New("scroll needs x, y, direction and amount")
	}
	movement, known := scrollMovement[arguments[2]]
	if !known {
		return nil, errors.New("unknown scroll direction")
	}
	amount, _ := strconv.Atoi(arguments[3])
	distance := float64(max(amount, 1) * scrollStep)
	return []pageStep{{method: "Input.dispatchMouseEvent", params: map[string]any{
		"type": "mouseWheel", "x": point[0], "y": point[1], "deltaX": movement[0] * distance, "deltaY": movement[1] * distance,
	}}}, nil
}

func keySteps(combo string) []pageStep {
	parts := strings.Split(combo, "+")
	modifiers := 0
	for _, part := range parts[:len(parts)-1] {
		modifiers |= modifierBits[strings.ToLower(part)]
	}
	key := parts[len(parts)-1]
	if named, known := xdotoolKeys[strings.ToLower(key)]; known {
		key = named
	}
	text := ""
	if len([]rune(key)) == 1 && modifiers&^8 == 0 {
		text = key
	}
	down := keyEventParams("keyDown", key, text, modifiers)
	up := keyEventParams("keyUp", key, "", modifiers)
	return []pageStep{{method: "Input.dispatchKeyEvent", params: down}, {method: "Input.dispatchKeyEvent", params: up}}
}

func keyEventParams(kind string, key string, text string, modifiers int) map[string]any {
	params := map[string]any{"type": kind, "key": key, "modifiers": modifiers}
	if kind == "keyDown" && text == "" {
		params["type"] = "rawKeyDown"
	}
	if text != "" {
		params["text"] = text
	}
	if code := virtualKeyCode(key); code != 0 {
		params["windowsVirtualKeyCode"] = code
	}
	return params
}
