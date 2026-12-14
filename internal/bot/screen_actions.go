package bot

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"
)

const (
	screenWidth       = 1280
	screenHeight      = 800
	maxTypedCharacter = 2000
	maxScrollAmount   = 25
	maxWait           = 10 * time.Second
)

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_]+(\+[A-Za-z0-9_]+)*$`)

var scrollButtons = map[string]string{"up": "4", "down": "5", "left": "6", "right": "7"}

type screenAction struct {
	Action    string  `json:"action"`
	X         *int    `json:"x"`
	Y         *int    `json:"y"`
	ToX       *int    `json:"to_x"`
	ToY       *int    `json:"to_y"`
	Text      string  `json:"text"`
	Keys      string  `json:"keys"`
	Direction string  `json:"direction"`
	Amount    int     `json:"amount"`
	Seconds   float64 `json:"seconds"`
}

func (action screenAction) arguments() ([]string, error) {
	switch action.Action {
	case "click":
		return action.click("1", "1")
	case "double_click":
		return action.click("1", "2")
	case "right_click":
		return action.click("3", "1")
	case "move":
		return action.pointAction("move")
	case "drag":
		return action.drag()
	case "type":
		return action.typeText()
	case "key":
		return action.pressKeys()
	case "scroll":
		return action.scroll()
	}
	return nil, fmt.Errorf("unknown action %q; use click, double_click, right_click, move, drag, type, key, scroll or wait", action.Action)
}

func (action screenAction) click(button string, count string) ([]string, error) {
	point, err := screenPoint(action.X, action.Y)
	if err != nil {
		return nil, err
	}
	return append([]string{"click"}, append(point, button, count)...), nil
}

func (action screenAction) pointAction(name string) ([]string, error) {
	point, err := screenPoint(action.X, action.Y)
	if err != nil {
		return nil, err
	}
	return append([]string{name}, point...), nil
}

func (action screenAction) drag() ([]string, error) {
	from, err := screenPoint(action.X, action.Y)
	if err != nil {
		return nil, err
	}
	to, err := screenPoint(action.ToX, action.ToY)
	if err != nil {
		return nil, fmt.Errorf("drag needs to_x and to_y: %w", err)
	}
	return append(append([]string{"drag"}, from...), to...), nil
}

func (action screenAction) typeText() ([]string, error) {
	if action.Text == "" {
		return nil, errors.New("type needs text")
	}
	if len(action.Text) > maxTypedCharacter {
		return nil, errors.New("text is too long; type at most 2000 characters at a time")
	}
	return []string{"type", action.Text}, nil
}

func (action screenAction) pressKeys() ([]string, error) {
	if !keyPattern.MatchString(action.Keys) {
		return nil, errors.New(`keys must look like Return, ctrl+l or ctrl+shift+t`)
	}
	return []string{"key", action.Keys}, nil
}

func (action screenAction) scroll() ([]string, error) {
	point, err := screenPoint(action.X, action.Y)
	if err != nil {
		return nil, err
	}
	button, known := scrollButtons[action.Direction]
	if !known {
		return nil, errors.New("scroll needs direction up, down, left or right")
	}
	amount := action.Amount
	if amount <= 0 {
		amount = 3
	}
	amount = min(amount, maxScrollAmount)
	return append([]string{"scroll"}, append(point, button, strconv.Itoa(amount))...), nil
}

func (action screenAction) wait() time.Duration {
	wait := time.Duration(action.Seconds * float64(time.Second))
	if wait <= 0 {
		return time.Second
	}
	return min(wait, maxWait)
}

func screenPoint(x *int, y *int) ([]string, error) {
	if x == nil || y == nil {
		return nil, errors.New("this action needs x and y")
	}
	if *x < 0 || *x >= screenWidth || *y < 0 || *y >= screenHeight {
		return nil, fmt.Errorf("x and y must be inside the %dx%d screen", screenWidth, screenHeight)
	}
	return []string{strconv.Itoa(*x), strconv.Itoa(*y)}, nil
}
