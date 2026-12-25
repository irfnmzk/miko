package fleet

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/agent/home"
)

const unsavedItemsShown = 8

func (service *Service) CheckUnsaved(ctx context.Context, botID string) error {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return err
	}
	if target.IsPC() {
		return nil
	}
	items, err := target.UnsavedItems(ctx, botID)
	if err != nil {
		return err
	}
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	service.saves.unsaved[botID] = unsavedText(items)
	return nil
}

func (service *Service) UnsavedLine(botID string) string {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	return service.saves.unsaved[botID]
}

func unsavedText(items []home.UnsavedItem) string {
	if len(items) == 0 {
		return ""
	}
	shown := []string{}
	for _, item := range items[:min(len(items), unsavedItemsShown)] {
		name := item.Name
		if item.Folder {
			name += "/"
		}
		shown = append(shown, fmt.Sprintf("`~/%s` (%s)", name, sizeText(item.Bytes)))
	}
	text := "Not kept: " + strings.Join(shown, ", ")
	if left := len(items) - len(shown); left > 0 {
		text += fmt.Sprintf(" and %d more", left)
	}
	return text + ". Fine for caches and installed programs; list anything you want to keep in ~/.mikosync (skill miko-saving)."
}
