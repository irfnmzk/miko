//go:build desktop

package desktop

import (
	"log"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type updateNotices struct {
	file    *savedFile
	mutex   sync.Mutex
	showing bool
}

func (notices *updateNotices) offer(update availableUpdate, show func()) {
	if update.UpdatedBy != updatedByApp {
		return
	}
	saved, err := notices.file.read()
	if err != nil {
		log.Printf("read the dismissed update: %v", err)
		return
	}
	if saved.DismissedUpdate == update.Version {
		return
	}
	notices.mutex.Lock()
	if notices.showing {
		notices.mutex.Unlock()
		return
	}
	notices.showing = true
	notices.mutex.Unlock()
	show()
}

func (notices *updateNotices) dismiss(version string) {
	if err := notices.file.update(func(saved *savedSettings) { saved.DismissedUpdate = version }); err != nil {
		log.Printf("save the dismissed update: %v", err)
	}
	notices.done()
}

func (notices *updateNotices) done() {
	notices.mutex.Lock()
	notices.showing = false
	notices.mutex.Unlock()
}

func showUpdateNotice(app *application.App, window *application.WebviewWindow, update availableUpdate, notices *updateNotices, flow updateFlow) {
	dialog := app.Dialog.Question().SetTitle("Update miko?").SetMessage("miko " + update.Version + " is available.").AttachToWindow(window)
	dialog.AddButton("Update").OnClick(func() {
		notices.done()
		go flow.start()
	})
	notNow := dialog.AddButton("Not now").OnClick(func() { notices.dismiss(update.Version) })
	dialog.SetDefaultButton(notNow).SetCancelButton(notNow).Show()
}
