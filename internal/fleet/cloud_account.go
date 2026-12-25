package fleet

import "context"

func (service *Service) CloudAccountOf(ctx context.Context, computerID string) string {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return ""
	}
	return record.SandboxAccount
}
