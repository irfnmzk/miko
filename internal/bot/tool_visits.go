package bot

import (
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

func (service *Service) countToolVisit(token string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.toolVisits[token]++
}

func (service *Service) ToolServerVisits(server harness.ToolServer) int {
	token, found := bearerTokenOf(server)
	if !found {
		return 0
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.toolVisits[token]
}

func bearerTokenOf(server harness.ToolServer) (string, bool) {
	for _, header := range server.Headers {
		if !strings.EqualFold(header.Name, "Authorization") {
			continue
		}
		return strings.CutPrefix(header.Value, "Bearer ")
	}
	return "", false
}
