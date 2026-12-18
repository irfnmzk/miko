package computer

import (
	"context"
	"errors"
	"fmt"
)

func (computer *Computer) LookAtScreen(ctx context.Context, botID string, token string) ([]byte, error) {
	if computer.options.PC {
		return computer.lookAtPCBrowser(ctx, botID)
	}
	if _, err := computer.Desktop(ctx, botID, token); err != nil {
		return nil, err
	}
	image, err := computer.inside(ctx, nil, execution{}, "miko-screen", "look", botID)
	if err != nil {
		computer.forgetIfStopped(err)
		return nil, fmt.Errorf("take screenshot: %w", err)
	}
	if len(image) == 0 {
		return nil, errors.New("take screenshot: the screenshot is empty")
	}
	return image, nil
}

func (computer *Computer) ActOnScreen(ctx context.Context, botID string, token string, action []string) error {
	if computer.options.PC {
		return computer.actOnPCBrowser(ctx, botID, action)
	}
	if _, err := computer.Desktop(ctx, botID, token); err != nil {
		return err
	}
	command := append([]string{"miko-screen", "act", botID}, action...)
	if _, err := computer.inside(ctx, nil, execution{}, command...); err != nil {
		computer.forgetIfStopped(err)
		return fmt.Errorf("act on screen: %w", err)
	}
	return nil
}
