package desktop

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/irfnmzk/miko/internal/device"
	"github.com/irfnmzk/miko/internal/fleet"
)

const stopContainerTimeout = 20 * time.Second

type deviceState struct {
	Mode       string `json:"mode"`
	Server     string `json:"server"`
	Name       string `json:"name"`
	HostKey    string `json:"hostKey"`
	ComputerID string `json:"computerId"`
	Connected  bool   `json:"connected"`
	Checked    bool   `json:"runtimeChecked"`
	Problem    string `json:"runtimeProblem"`
}

type deviceRequest struct {
	ComputerID string `json:"computerId"`
	Token      string `json:"token"`
	ServerKey  string `json:"serverKey"`
}

type deviceLink struct {
	home      string
	runtime   string
	announce  func()
	mutex     sync.Mutex
	hostKey   ssh.Signer
	stop      context.CancelFunc
	finished  chan struct{}
	connected bool
}

func (link *deviceLink) key() (ssh.Signer, error) {
	link.mutex.Lock()
	defer link.mutex.Unlock()
	if link.hostKey != nil {
		return link.hostKey, nil
	}
	signer, err := device.LoadHostKey(filepath.Join(link.home, "device.key"))
	if err != nil {
		return nil, err
	}
	link.hostKey = signer
	return signer, nil
}

func (link *deviceLink) publicKey() string {
	signer, err := link.key()
	if err != nil {
		return ""
	}
	return device.PublicKey(signer)
}

func (link *deviceLink) start(saved savedDevice, forgotten func()) error {
	signer, err := link.key()
	if err != nil {
		return err
	}
	agent, err := device.NewAgent(device.Link{Server: saved.Server, Token: saved.Token, ServerKey: saved.ServerKey}, signer, link.runtime, link.setConnected)
	if err != nil {
		return err
	}
	link.end()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	link.mutex.Lock()
	link.stop = cancel
	link.finished = finished
	link.mutex.Unlock()
	go func() {
		defer close(finished)
		if err := agent.Run(ctx); errors.Is(err, device.ErrForgotten) {
			log.Printf("the server removed this device")
			forgotten()
		}
	}()
	return nil
}

func (link *deviceLink) setConnected(connected bool) {
	link.mutex.Lock()
	link.connected = connected
	link.mutex.Unlock()
	link.announce()
}

func (link *deviceLink) isConnected() bool {
	link.mutex.Lock()
	defer link.mutex.Unlock()
	return link.connected
}

func (link *deviceLink) end() {
	link.mutex.Lock()
	stop, finished := link.stop, link.finished
	link.stop, link.finished = nil, nil
	link.mutex.Unlock()
	if stop == nil {
		return
	}
	stop()
	<-finished
}

func (link *deviceLink) stopContainer(computerID string) {
	ctx, cancel := context.WithTimeout(context.Background(), stopContainerTimeout)
	defer cancel()
	if err := exec.CommandContext(ctx, link.runtime, "stop", fleet.ContainerName(computerID)).Run(); err != nil {
		log.Printf("stop this device's computer: %v", err)
	}
}

func decodeDeviceRequest(payload string) (deviceRequest, error) {
	content, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return deviceRequest{}, fmt.Errorf("read device link: %w", err)
	}
	var request deviceRequest
	if err := json.Unmarshal(content, &request); err != nil {
		return deviceRequest{}, fmt.Errorf("read device link: %w", err)
	}
	if request.ComputerID == "" || request.Token == "" || request.ServerKey == "" {
		return deviceRequest{}, errors.New("the device link is missing a part")
	}
	return request, nil
}

func machineName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "My computer"
	}
	return name
}
