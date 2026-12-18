package bot

import (
	"bytes"
	"context"
	"path"
	"time"
)

const screenshotFolder = "screenshots"

func (service *Service) shareScreenshot(ctx context.Context, botID string, image []byte) string {
	if service.options.Computers == nil {
		return "Your screen (1280x800). It could not be posted: this workspace has no computers."
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "Your screen (1280x800). It could not be posted: " + err.Error()
	}
	file := path.Join(service.workingHome(botID), screenshotFolder, "screen-"+time.Now().Format("20060102-150405")+".png")
	if err := service.options.Computers.ForBot(botID).WriteFile(ctx, file, bytes.NewReader(image)); err != nil {
		return "Your screen (1280x800). It could not be saved for the user: " + err.Error()
	}
	if _, err := service.options.Sessions.PostBotMessage(ctx, service.cardChat(ctx, record), botID, "", []string{file}); err != nil {
		return "Your screen (1280x800). It could not be posted: " + err.Error()
	}
	return "Your screen (1280x800). It is posted in the chat above your reply; do not describe where it is."
}
