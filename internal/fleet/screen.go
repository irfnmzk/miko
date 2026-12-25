package fleet

import (
	"context"
	"net"
)

type Screen struct {
	URL  string
	Dial func(ctx context.Context, network string, address string) (net.Conn, error)
}

func (service *Service) LookAtScreen(ctx context.Context, botID string, token string) ([]byte, error) {
	target, err := service.computerToUse(ctx, botID)
	if err != nil {
		return nil, err
	}
	return target.LookAtScreen(ctx, botID, token)
}

func (service *Service) ActOnScreen(ctx context.Context, botID string, token string, action []string) error {
	target, err := service.computerToUse(ctx, botID)
	if err != nil {
		return err
	}
	return target.ActOnScreen(ctx, botID, token, action)
}

func (service *Service) WakeDesktop(ctx context.Context, botID string, token string) error {
	target, err := service.computerToUse(ctx, botID)
	if err != nil {
		return err
	}
	_, err = target.Desktop(ctx, botID, token)
	return err
}

func (service *Service) IsAwake(botID string) bool {
	target, err := service.computerOfBot(context.Background(), botID)
	if err != nil {
		return false
	}
	return target.IsAwake(botID)
}

func (service *Service) Screen(ctx context.Context, botID string, token string) (Screen, error) {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return Screen{}, err
	}
	url, err := target.ScreenURL(ctx, botID, token)
	if err != nil {
		return Screen{}, err
	}
	dial := func(ctx context.Context, _ string, address string) (net.Conn, error) {
		return target.DialScreen(ctx, address)
	}
	return Screen{URL: url, Dial: dial}, nil
}
