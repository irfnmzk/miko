package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/mcp"
)

const (
	screenControlLease = 90 * time.Second
	screenSettleTime   = 600 * time.Millisecond
	screenImageType    = "image/jpeg"
)

var errUserHasScreen = errors.New("the user has your screen right now; wait until they give it back. Your shell, files and browser command still work")

type ScreenControl struct {
	Look  func(ctx context.Context, botID string, token string) ([]byte, error)
	Act   func(ctx context.Context, botID string, token string, action []string) error
	Wake  func(ctx context.Context, botID string, token string) error
	Awake func(botID string) bool
}

const computerObserveDescription = "Take a screenshot of your computer screen (1280x800) to see what is actually on it, including the mouse pointer. Use it when the browser command cannot tell you enough: to check how a page looks, to find a dialog, popup or banner outside the page, or when a page has no usable elements. Prefer browser snapshot for normal page work; it is cheaper and more exact. Only you see it, unless you set share to true: then it is also posted in the chat for the user. Use share whenever the user asks to see your screen or a screenshot."

const computerActDescription = "Use the mouse and keyboard on your computer screen, by pixel coordinates from a computer_observe screenshot (x right, y down, top left is 0,0). Returns a new screenshot. Only use it when the browser command cannot do the step, such as Chrome dialogs, permission bubbles or canvas apps. Actions: click, double_click, right_click, move (x, y); drag (x, y, to_x, to_y); type (text, typed at the focused place); key (keys, such as Return, Escape, ctrl+l, ctrl+shift+t); scroll (x, y, direction up/down/left/right, amount in notches); wait (seconds, up to 10). Never type passwords or codes: sign_in types a login saved in your vault, and request_takeover is for steps only a person can do."

var computerObserveSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "share": {"type": "boolean", "description": "Also post this screenshot in the chat for the user to see."}
  }
}`)

var computerActSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "action": {"type": "string", "enum": ["click", "double_click", "right_click", "move", "drag", "type", "key", "scroll", "wait"]},
    "x": {"type": "integer"},
    "y": {"type": "integer"},
    "to_x": {"type": "integer"},
    "to_y": {"type": "integer"},
    "text": {"type": "string"},
    "keys": {"type": "string"},
    "direction": {"type": "string", "enum": ["up", "down", "left", "right"]},
    "amount": {"type": "integer"},
    "seconds": {"type": "number"}
  },
  "required": ["action"]
}`)

func screenTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "computer_observe", Description: computerObserveDescription, InputSchema: computerObserveSchema},
		{Name: "computer_act", Description: computerActDescription, InputSchema: computerActSchema},
	}
}

func (box toolbox) observeScreen(ctx context.Context, arguments json.RawMessage) (mcp.Result, error) {
	var input struct {
		Share bool `json:"share"`
	}
	if len(arguments) > 0 {
		json.Unmarshal(arguments, &input)
	}
	image, err := box.service.lookAtScreen(ctx, box.botID)
	if err != nil {
		return mcp.Result{}, err
	}
	text := "Your screen (1280x800)."
	if input.Share {
		text = box.service.shareScreenshot(ctx, box.botID, image)
	}
	return mcp.Result{Text: text, Image: image, ImageType: screenImageType}, nil
}

func (box toolbox) actOnScreen(ctx context.Context, arguments json.RawMessage) (mcp.Result, error) {
	var action screenAction
	if err := json.Unmarshal(arguments, &action); err != nil {
		return mcp.Result{}, errors.New("arguments must be an object with an action")
	}
	if err := box.service.actOnScreen(ctx, box.botID, action); err != nil {
		return mcp.Result{}, err
	}
	if err := pause(ctx, screenSettleTime); err != nil {
		return mcp.Result{}, err
	}
	image, err := box.service.lookAtScreen(ctx, box.botID)
	if err != nil {
		return mcp.TextResult(fmt.Sprintf("Did %s, but could not take a new screenshot: %v", action.Action, err)), nil
	}
	return mcp.Result{Text: "Did " + action.Action + ". Your screen now:", Image: image, ImageType: screenImageType}, nil
}

func (service *Service) lookAtScreen(ctx context.Context, botID string) ([]byte, error) {
	if service.options.Screen.Look == nil {
		return nil, errors.New("this workspace has no bot computer screen")
	}
	token, err := service.ScreenToken(ctx, botID)
	if err != nil {
		return nil, err
	}
	return service.options.Screen.Look(ctx, botID, token)
}

func (service *Service) actOnScreen(ctx context.Context, botID string, action screenAction) error {
	if service.options.Screen.Act == nil {
		return errors.New("this workspace has no bot computer screen")
	}
	if service.UserHoldsScreen(botID) {
		return errUserHasScreen
	}
	if action.Action == "wait" {
		return pause(ctx, action.wait())
	}
	arguments, err := action.arguments()
	if err != nil {
		return err
	}
	token, err := service.ScreenToken(ctx, botID)
	if err != nil {
		return err
	}
	return service.options.Screen.Act(ctx, botID, token, arguments)
}

func (service *Service) HoldScreen(ctx context.Context, botID string, held bool) error {
	if _, err := service.options.Store.Bot(ctx, botID); err != nil {
		return err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if !held {
		delete(service.screenHolds, botID)
		return nil
	}
	service.screenHolds[botID] = service.options.Now().Add(screenControlLease)
	return nil
}

func (service *Service) UserHoldsScreen(botID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	until, found := service.screenHolds[botID]
	return found && service.options.Now().Before(until)
}

func pause(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
