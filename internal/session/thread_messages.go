package session

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
)

func (service *Service) PostThreadUpdate(ctx context.Context, sessionID string, thread api.ThreadMention) error {
	return service.postStandingResult(ctx, sessionID, messagePayload{Thread: &thread}, "")
}

func (service *Service) PostThreadRequest(ctx context.Context, sessionID string, thread api.ThreadMention, request string) error {
	return service.postStandingResult(ctx, sessionID, messagePayload{Thread: &thread}, request)
}
