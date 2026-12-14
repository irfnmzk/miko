//go:build desktop

package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/irfnmzk/miko/internal/workspace"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const shutdownTimeout = 15 * time.Second

func Run(settings workspace.Settings) error {
	home, err := workspace.PrepareHome(settings.Home)
	if err != nil {
		return err
	}
	settings.Home = home
	if settings.Listen == nil {
		settings.Listen = ListenOnSavedPort(home)
	}
	windowKey, err := newWindowKey()
	if err != nil {
		return err
	}
	var running *workspace.Workspace
	var window *application.WebviewWindow
	app := application.New(application.Options{
		Name:        "miko",
		Description: "AI teammates on your own machine",
		Linux:       application.LinuxOptions{ProgramName: "miko"},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               instanceID(home),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { bringToFront(window) },
		},
		OnShutdown: func() { stopEverything(running) },
		RawMessageHandler: func(_ application.Window, message string, origin *application.OriginInfo) {
			handleWindowMessage(window, running, windowKey, message, origin)
		},
	})
	running, err = workspace.Start(settings)
	if err != nil {
		return err
	}
	log.Printf("miko is running at http://%s (home %s)", running.Address(), home)
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "miko",
		Width:     1280,
		Height:    820,
		MinWidth:  360,
		MinHeight: 480,
		URL:       "http://" + running.Address(),
		Frameless: true,
	})
	window.RegisterHook(events.Common.WindowClosing, confirmQuitWhileWorking(app, window, running))
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		window.ExecJS(windowKeyScript(windowKey))
	})
	reportMaximisedChanges(window)
	go quitWhenTheWorkspaceFails(app, running)
	go quitOnSignal(app)
	return app.Run()
}

func confirmQuitWhileWorking(app *application.App, window *application.WebviewWindow, running *workspace.Workspace) func(event *application.WindowEvent) {
	var confirmed atomic.Bool
	return func(event *application.WindowEvent) {
		working := running.RunningTurns()
		if confirmed.Load() || working == 0 {
			return
		}
		event.Cancel()
		dialog := app.Dialog.Question().SetTitle("Quit miko?").SetMessage(quitQuestion(working)).AttachToWindow(window)
		dialog.AddButton("Quit").OnClick(func() {
			confirmed.Store(true)
			go window.Close()
		})
		keepWorking := dialog.AddButton("Keep working")
		dialog.SetDefaultButton(keepWorking).SetCancelButton(keepWorking).Show()
	}
}

func handleWindowMessage(window *application.WebviewWindow, running *workspace.Workspace, windowKey string, message string, origin *application.OriginInfo) {
	if window == nil || running == nil || origin == nil || !fromMikoPage(origin.Origin, running.Address()) {
		return
	}
	action, known := parseWindowMessage(message, windowKey)
	if !known {
		return
	}
	switch action {
	case actionMinimise:
		window.Minimise()
	case actionToggleMaximise:
		window.ToggleMaximise()
	case actionClose:
		go window.Close()
	case actionReportState:
		window.ExecJS(windowStateScript(window.IsMaximised()))
	}
}

func reportMaximisedChanges(window *application.WebviewWindow) {
	report := func(*application.WindowEvent) { window.ExecJS(windowStateScript(window.IsMaximised())) }
	window.OnWindowEvent(events.Common.WindowMaximise, report)
	window.OnWindowEvent(events.Common.WindowUnMaximise, report)
	window.OnWindowEvent(events.Common.WindowRestore, report)
}

func stopEverything(running *workspace.Workspace) {
	if running == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := running.Stop(ctx); err != nil {
		log.Printf("stop workspace: %v", err)
	}
	if err := running.StopComputer(ctx); err != nil {
		log.Printf("stop computer: %v", err)
	}
}

func quitWhenTheWorkspaceFails(app *application.App, running *workspace.Workspace) {
	err := <-running.Failed()
	log.Printf("workspace stopped: %v", err)
	app.Quit()
}

func quitOnSignal(app *application.App) {
	interrupted, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-interrupted.Done()
	app.Quit()
}

func bringToFront(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	window.Restore()
	window.Show()
	window.Focus()
}

func instanceID(home string) string {
	digest := sha256.Sum256([]byte(home))
	return "dev.miko.desktop.home" + hex.EncodeToString(digest[:6])
}
