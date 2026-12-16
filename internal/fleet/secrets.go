package fleet

import (
	"context"

	"github.com/irfnmzk/miko/internal/computer"
)

func (service *Service) WriteSecretFiles(ctx context.Context, botID string, files []computer.SecretFile) error {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return err
	}
	return target.WriteSecretFiles(ctx, botID, files)
}

func (service *Service) ClearSecretFiles(ctx context.Context, botID string) error {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return err
	}
	return target.ClearSecretFiles(ctx, botID)
}

func (service *Service) FillLogin(ctx context.Context, botID string, request []byte) (string, error) {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return "", err
	}
	return target.FillLogin(ctx, botID, request)
}
