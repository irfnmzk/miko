//go:build desktop

package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"

	"github.com/irfnmzk/miko/internal/workspace"
	"github.com/irfnmzk/miko/web"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const webviewFolder = "webview"

func Run(settings workspace.Settings) error {
	home, err := workspace.PrepareHome(settings.Home)
	if err != nil {
		return err
	}
	settings.Home = home
	stopLogging, err := logToHome(home)
	if err != nil {
		return err
	}
	defer stopLogging()
	loadShellEnvironment()
	windowKey, err := newWindowKey()
	if err != nil {
		return err
	}
	opened := newShell(settings)
	updateChecks, stopUpdateChecks := context.WithCancel(context.Background())
	defer stopUpdateChecks()
	icon := appIcon()
	var window *application.WebviewWindow
	app := application.New(application.Options{
		Name:        "miko",
		Description: "AI teammates on your own machine",
		Icon:        icon,
		Linux:       application.LinuxOptions{ProgramName: "miko"},
		Windows:     application.WindowsOptions{WebviewUserDataPath: filepath.Join(home, webviewFolder)},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               instanceID(home),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { bringToFront(window) },
		},
		OnShutdown: func() {
			stopUpdateChecks()
			opened.shutdown()
		},
		RawMessageHandler: func(_ application.Window, message string, origin *application.OriginInfo) {
			handleWindowMessage(window, opened, windowKey, message, origin)
		},
	})
	if err := keepCookies(home); err != nil {
		log.Printf("sign-ins won't survive a restart: %v", err)
	}
	startAddress, err := opened.begin()
	if err != nil {
		return err
	}
	opened.pcs.resumeAll()
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "miko",
		Width:     1280,
		Height:    820,
		MinWidth:  360,
		MinHeight: 480,
		URL:       startAddress,
		Frameless: true,
		Linux:     application.LinuxWindow{Icon: icon},
	})
	opened.navigate = func(address string) { window.SetURL(address) }
	opened.announce = func(state deviceState) { window.ExecJS(deviceStateScript(state)) }
	window.RegisterHook(events.Common.WindowClosing, confirmQuitWhileWorking(app, window, opened))
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		window.ExecJS(windowKeyScript(windowKey))
		go opened.announceState()
	})
	reportMaximisedChanges(window)
	go quitWhenTheWorkspaceFails(app, opened)
	go opened.watchServer(serverCheckEvery)
	go newUpdateChecker(opened).watch(updateChecks)
	go quitOnSignal(app)
	return app.Run()
}

func confirmQuitWhileWorking(app *application.App, window *application.WebviewWindow, opened *shell) func(event *application.WindowEvent) {
	var confirmed atomic.Bool
	return func(event *application.WindowEvent) {
		running := opened.workspace()
		if running == nil || confirmed.Load() {
			return
		}
		working := running.RunningTurns()
		if working == 0 {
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

func handleWindowMessage(window *application.WebviewWindow, opened *shell, windowKey string, message string, origin *application.OriginInfo) {
	if window == nil || origin == nil {
		return
	}
	if !opened.trusts(origin.Origin) {
		log.Printf("ignored a window message from %s", origin.Origin)
		return
	}
	request, known := parseWindowMessage(message, windowKey)
	if !known {
		return
	}
	switch request.action {
	case actionMinimise:
		window.Minimise()
	case actionToggleMaximise:
		window.ToggleMaximise()
	case actionClose:
		go window.Close()
	case actionReportState:
		window.ExecJS(windowStateScript(window.IsMaximised()))
	case actionLeaveServer:
		go opened.leaveServer()
	case actionSwitch:
		go opened.switchTo(request.target)
	case actionForget:
		go opened.forget(request.target)
	case actionAddServer:
		go opened.openStartPage()
	case actionRegisterPC:
		go opened.registerPC(request.target)
	case actionOpenURL:
		if err := application.Get().Browser.OpenURL(request.target); err != nil {
			log.Printf("open %s in the browser: %v", request.target, err)
		}
	}
}

func reportMaximisedChanges(window *application.WebviewWindow) {
	report := func(*application.WindowEvent) { window.ExecJS(windowStateScript(window.IsMaximised())) }
	window.OnWindowEvent(events.Common.WindowMaximise, report)
	window.OnWindowEvent(events.Common.WindowUnMaximise, report)
	window.OnWindowEvent(events.Common.WindowRestore, report)
}

func quitWhenTheWorkspaceFails(app *application.App, opened *shell) {
	err := <-opened.failed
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

func appIcon() []byte {
	icon, err := fs.ReadFile(web.Files(), "icon-512.png")
	if err != nil {
		log.Printf("read app icon: %v", err)
		return nil
	}
	return icon
}
