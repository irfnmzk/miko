package thread

import (
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

var linkEscaper = strings.NewReplacer("[", "(", "]", ")")

func TaskLink(task store.BotTask) string {
	return fmt.Sprintf("[%s](task:%s)", linkEscaper.Replace(task.Title), task.ID)
}

func (service *Service) noteUserAction(task store.BotTask, action string) {
	if task.BotID == "" {
		return
	}
	service.options.Inbox.Note(task.BotID, "The user "+strings.Replace(action, "{task}", TaskLink(task), 1)+".")
}
