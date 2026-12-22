//go:build desktop

package desktop

import (
	"context"
	"log"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

const fallbackNoticeID = "miko"

type desktopNotices struct {
	service *notifications.NotificationService
	started atomic.Bool
}

func newDesktopNotices() *desktopNotices {
	return &desktopNotices{service: notifications.New()}
}

func (notices *desktopNotices) ServiceName() string {
	return "miko desktop notifications"
}

func (notices *desktopNotices) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	if err := notices.service.ServiceStartup(ctx, options); err != nil {
		log.Printf("desktop notifications are off: %v", err)
		return nil
	}
	notices.started.Store(true)
	return nil
}

func (notices *desktopNotices) ServiceShutdown() error {
	if !notices.started.Load() {
		return nil
	}
	return notices.service.ServiceShutdown()
}

func (notices *desktopNotices) show(target string) {
	notice, readable := readDesktopNotice(target)
	if !readable || !notices.started.Load() {
		return
	}
	id := notice.Tag
	if id == "" {
		id = fallbackNoticeID
	}
	options := notifications.NotificationOptions{
		ID:    id,
		Title: notice.Title,
		Body:  notice.Body,
		Data:  map[string]any{"url": notice.URL},
	}
	if err := notices.service.SendNotification(options); err != nil {
		log.Printf("show a desktop notification: %v", err)
	}
}

func (notices *desktopNotices) whenClicked(open func(path string)) {
	notices.service.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			log.Printf("read a desktop notification click: %v", result.Error)
			return
		}
		path, isText := result.Response.UserInfo["url"].(string)
		if isText && isMikoPath(path) {
			open(path)
		}
	})
}

type pathOpener struct {
	mutex   sync.Mutex
	window  *application.WebviewWindow
	pending string
}

func (opener *pathOpener) open(path string) {
	opener.mutex.Lock()
	defer opener.mutex.Unlock()
	if opener.window == nil {
		opener.pending = path
		return
	}
	bringToFront(opener.window)
	opener.window.ExecJS(openPathScript(path))
}

func (opener *pathOpener) windowReady(window *application.WebviewWindow) {
	opener.mutex.Lock()
	defer opener.mutex.Unlock()
	opener.window = window
	if opener.pending == "" {
		return
	}
	window.ExecJS(loadPathScript(opener.pending))
	opener.pending = ""
}
