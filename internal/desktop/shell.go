package desktop

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/workspace"
	"github.com/irfnmzk/miko/web"
)

const (
	browserCloseLimit = 5 * time.Second
	shutdownTimeout   = 15 * time.Second
	chooserGrace      = time.Second
)

type shell struct {
	settings    workspace.Settings
	file        *savedFile
	navigate    func(url string)
	announce    func(state deviceState)
	failed      chan error
	mutex       sync.Mutex
	running     *workspace.Workspace
	chooser     *http.Server
	address     string
	update      *availableUpdate
	appVersion  string
	pcs         *pcAgents
	mikoFolder  string
	unreachable string
	answers     func(server string) bool
}

func newShell(settings workspace.Settings) *shell {
	opened := &shell{settings: settings, file: &savedFile{home: settings.Home}, failed: make(chan error, 1), navigate: func(string) {}, announce: func(deviceState) {}, pcs: newPCAgents(settings.Home, agent.Start), mikoFolder: mikoFolderOnThisPC(), answers: serverAnswers}
	opened.pcs.changed = func() { go opened.announceState() }
	return opened
}

func (opened *shell) begin() (string, error) {
	saved, err := opened.file.read()
	if err != nil {
		return "", err
	}
	switch chosenMode(saved, opened.settings.Home) {
	case modeLocal:
		return opened.startHere()
	case modeServer:
		return opened.openServer(saved.Server), nil
	}
	return opened.openChooser()
}

func (opened *shell) runHere() error {
	if err := opened.file.update(func(saved *savedSettings) { saved.Mode = modeLocal }); err != nil {
		return err
	}
	address, err := opened.startHere()
	if err != nil {
		return err
	}
	opened.leaveChooser(address)
	return nil
}

func (opened *shell) connect(link string) error {
	server, err := serverOfLink(link)
	if err != nil {
		return err
	}
	err = opened.file.update(func(saved *savedSettings) {
		saved.Mode, saved.Server = modeServer, server
		saved.remember(server)
	})
	if err != nil {
		return err
	}
	opened.leaveChooser(link)
	return nil
}

func (opened *shell) switchTo(target string) {
	if target == localTarget {
		opened.switchToLocal()
		return
	}
	saved, err := opened.file.read()
	if err != nil || !saved.knows(target) {
		log.Printf("switch to %s: not a saved server", target)
		return
	}
	if err := opened.file.update(func(saved *savedSettings) { saved.Mode, saved.Server = modeServer, target }); err != nil {
		log.Printf("switch to %s: %v", target, err)
		return
	}
	opened.navigate(opened.openServer(target))
}

func (opened *shell) switchToLocal() {
	opened.setUnreachable("")
	if err := opened.file.update(func(saved *savedSettings) { saved.Mode = modeLocal }); err != nil {
		log.Printf("switch to this computer: %v", err)
		return
	}
	address, err := opened.startHere()
	if err != nil {
		log.Printf("start miko on this computer: %v", err)
		return
	}
	opened.navigate(address)
}

func (opened *shell) forget(server string) {
	saved, err := opened.file.read()
	if err != nil {
		return
	}
	wasCurrent := saved.Mode == modeServer && saved.Server == server
	if err := opened.file.update(func(saved *savedSettings) { saved.forget(server) }); err != nil {
		log.Printf("forget %s: %v", server, err)
		return
	}
	if wasCurrent {
		opened.openStartPage()
		return
	}
	opened.announceState()
}

func (opened *shell) openStartPage() {
	opened.setUnreachable("")
	address, err := opened.openChooser()
	if err != nil {
		log.Printf("open the start page: %v", err)
		return
	}
	opened.navigate(address)
}

func (opened *shell) leaveChooser(address string) {
	opened.navigate(address)
	go func() {
		time.Sleep(chooserGrace)
		opened.closeChooser()
	}()
}

func (opened *shell) leaveServer() {
	if hasLocalWorkspace(opened.settings.Home) {
		opened.switchToLocal()
		return
	}
	if err := opened.file.update(func(saved *savedSettings) { saved.Mode, saved.Server = "", "" }); err != nil {
		log.Printf("leave the server: %v", err)
		return
	}
	opened.openStartPage()
}

func (opened *shell) startHere() (string, error) {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	if opened.running == nil {
		settings := opened.settings
		if settings.Listen == nil {
			settings.Listen = listenOnSavedPort(opened.file)
		}
		running, err := workspace.Start(settings)
		if err != nil {
			return "", err
		}
		log.Printf("miko is running at http://%s (home %s)", running.Address(), settings.Home)
		opened.running = running
		go opened.watch(running)
	}
	code, err := opened.running.NewPairingCode(context.Background())
	if err != nil {
		return "", err
	}
	return "http://" + opened.running.Address() + "/pair#code=" + code, nil
}

func (opened *shell) watch(running *workspace.Workspace) {
	err := <-running.Failed()
	select {
	case opened.failed <- err:
	default:
	}
}

func (opened *shell) openChooser() (string, error) {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	if opened.chooser != nil {
		return "http://" + opened.address + "/", nil
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("open the start page: %w", err)
	}
	opened.address = listener.Addr().String()
	opened.chooser = &http.Server{Handler: chooserHandler(web.Files(), chooserActions{runHere: opened.runHere, connect: opened.connect, retry: opened.retryServer, unreachable: opened.unreachableServer})}
	go opened.chooser.Serve(listener)
	return "http://" + opened.address + "/", nil
}

func (opened *shell) closeChooser() {
	opened.mutex.Lock()
	chooser := opened.chooser
	opened.chooser = nil
	opened.mutex.Unlock()
	if chooser != nil {
		chooser.Close()
	}
}

func (opened *shell) trustedOrigins() []string {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	origins := []string{}
	if opened.running != nil {
		origins = append(origins, "http://"+opened.running.Address())
	}
	if opened.chooser != nil {
		origins = append(origins, "http://"+opened.address)
	}
	if saved, err := opened.file.read(); err == nil {
		origins = append(origins, saved.serverList()...)
	}
	return origins
}

func (opened *shell) trusts(pageURL string) bool {
	for _, origin := range opened.trustedOrigins() {
		if pageOf(pageURL, origin) {
			return true
		}
	}
	return false
}

func (opened *shell) workspace() *workspace.Workspace {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	return opened.running
}

func (opened *shell) state() deviceState {
	saved, _ := opened.file.read()
	opened.mutex.Lock()
	var update *availableUpdate
	if opened.update != nil {
		current := *opened.update
		update = &current
	}
	opened.mutex.Unlock()
	return deviceState{Mode: chosenMode(saved, opened.settings.Home), Server: saved.Server, Servers: saved.serverList(), AppVersion: opened.appVersion, Update: update, PCs: opened.pcs.servers()}
}

func (opened *shell) offerUpdate(update availableUpdate) {
	opened.mutex.Lock()
	if opened.update != nil && opened.update.Version == update.Version {
		update.Progress, update.Problem = opened.update.Progress, opened.update.Problem
	}
	opened.update = &update
	opened.mutex.Unlock()
	opened.announceState()
}

func (opened *shell) announceState() {
	opened.announce(opened.state())
}

func mikoFolderOnThisPC() string {
	base, err := computer.PCBaseFolder()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "miko")
}

func (opened *shell) closeBrowsersOnThisPC() {
	if opened.mikoFolder == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), browserCloseLimit)
	defer cancel()
	computer.ClosePCBrowsers(ctx, opened.mikoFolder)
}

func (opened *shell) registerPC(joinToken string) {
	saved, err := opened.file.read()
	if err != nil || saved.Mode != modeServer || saved.Server == "" {
		log.Printf("register this pc: the window isn't on a server")
		return
	}
	opened.pcs.register(saved.Server, joinToken)
}

func (opened *shell) shutdown() {
	opened.pcs.stopAll()
	opened.closeBrowsersOnThisPC()
	opened.closeChooser()
	running := opened.workspace()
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
