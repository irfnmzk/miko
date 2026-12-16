package desktop

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/workspace"
	"github.com/irfnmzk/miko/web"
)

const (
	shutdownTimeout = 15 * time.Second
	chooserGrace    = time.Second
)

type shell struct {
	settings workspace.Settings
	file     *savedFile
	link     *deviceLink
	runtime  *runtimeCheck
	navigate func(url string)
	announce func(state deviceState)
	failed   chan error
	mutex    sync.Mutex
	running  *workspace.Workspace
	chooser  *http.Server
	address  string
}

func newShell(settings workspace.Settings) *shell {
	opened := &shell{settings: settings, file: &savedFile{home: settings.Home}, failed: make(chan error, 1), navigate: func(string) {}, announce: func(deviceState) {}}
	opened.link = &deviceLink{home: settings.Home, runtime: settings.ContainerCommand, announce: opened.announceState}
	opened.runtime = &runtimeCheck{runtime: settings.ContainerCommand}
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
		opened.resumeDevice(saved)
		return saved.Server, nil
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
	if err := opened.file.update(func(saved *savedSettings) { saved.Mode, saved.Server = modeServer, server }); err != nil {
		return err
	}
	saved, err := opened.file.read()
	if err != nil {
		return err
	}
	opened.resumeDevice(saved)
	opened.leaveChooser(link)
	return nil
}

func (opened *shell) leaveChooser(address string) {
	opened.navigate(address)
	go func() {
		time.Sleep(chooserGrace)
		opened.closeChooser()
	}()
}

func (opened *shell) leaveServer() {
	opened.deviceOff()
	if err := opened.file.update(func(saved *savedSettings) { saved.Mode, saved.Server = "", "" }); err != nil {
		log.Printf("forget the server: %v", err)
	}
	address, err := opened.openChooser()
	if err != nil {
		log.Printf("open the start page: %v", err)
		return
	}
	opened.navigate(address)
}

func (opened *shell) startHere() (string, error) {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	if opened.running == nil {
		settings := opened.settings
		if settings.Listen == nil {
			settings.Listen = ListenOnSavedPort(settings.Home)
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
	opened.chooser = &http.Server{Handler: chooserHandler(web.Files(), chooserActions{runHere: opened.runHere, connect: opened.connect})}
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
	if saved, err := opened.file.read(); err == nil && saved.Mode == modeServer {
		origins = append(origins, saved.Server)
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

func (opened *shell) resumeDevice(saved savedSettings) {
	if saved.Device == nil || saved.Device.Server != saved.Server {
		return
	}
	if err := opened.link.start(*saved.Device, opened.forgetDevice); err != nil {
		log.Printf("connect this device: %v", err)
	}
}

func (opened *shell) deviceOn(payload string) error {
	request, err := decodeDeviceRequest(payload)
	if err != nil {
		return err
	}
	saved, err := opened.file.read()
	if err != nil {
		return err
	}
	if saved.Mode != modeServer {
		return errors.New("this app runs miko itself; its built-in computer is already this device")
	}
	if found := opened.runtime.refresh(context.Background()); found != "" {
		opened.announceState()
		return errors.New(found)
	}
	device := savedDevice{Server: saved.Server, ComputerID: request.ComputerID, Token: request.Token, ServerKey: request.ServerKey}
	if err := opened.file.update(func(saved *savedSettings) { saved.Device = &device }); err != nil {
		return err
	}
	if err := opened.link.start(device, opened.forgetDevice); err != nil {
		return err
	}
	log.Printf("this device is now computer %s on %s", device.ComputerID, device.Server)
	opened.announceState()
	return nil
}

func (opened *shell) deviceOff() {
	opened.link.end()
	saved, err := opened.file.read()
	if err != nil || saved.Device == nil {
		return
	}
	opened.link.stopContainer(saved.Device.ComputerID)
	opened.forgetDevice()
}

func (opened *shell) forgetDevice() {
	if err := opened.file.update(func(saved *savedSettings) { saved.Device = nil }); err != nil {
		log.Printf("forget this device: %v", err)
	}
	opened.announceState()
}

func (opened *shell) state() deviceState {
	saved, _ := opened.file.read()
	state := deviceState{Mode: chosenMode(saved, opened.settings.Home), Server: saved.Server, Name: machineName(), HostKey: opened.link.publicKey()}
	state.Checked, state.Problem = opened.runtime.last()
	if saved.Device != nil && saved.Device.Server == saved.Server {
		state.ComputerID = saved.Device.ComputerID
		state.Connected = opened.link.isConnected()
	}
	return state
}

func (opened *shell) announceState() {
	opened.announce(opened.state())
}

func (opened *shell) recheckRuntime() {
	opened.announceState()
	opened.runtime.refresh(context.Background())
	opened.announceState()
}

func (opened *shell) shutdown() {
	opened.closeChooser()
	opened.link.end()
	if saved, err := opened.file.read(); err == nil && saved.Device != nil {
		opened.link.stopContainer(saved.Device.ComputerID)
	}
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
