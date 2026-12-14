package computer

import (
	"context"
	"errors"
	"fmt"
)

func (computer *Computer) LookAtScreen(ctx context.Context, botID string, token string) ([]byte, error) {
	if _, err := computer.Desktop(ctx, botID, token); err != nil {
		return nil, err
	}
	image, err := computer.docker(ctx, nil, "exec", computer.options.Name, "miko-screen", "look", botID)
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
	if _, err := computer.Desktop(ctx, botID, token); err != nil {
		return err
	}
	arguments := append([]string{"exec", computer.options.Name, "miko-screen", "act", botID}, action...)
	if _, err := computer.docker(ctx, nil, arguments...); err != nil {
		computer.forgetIfStopped(err)
		return fmt.Errorf("act on screen: %w", err)
	}
	return nil
}
