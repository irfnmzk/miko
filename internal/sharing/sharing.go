package sharing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/tailnet"
)

const (
	CheckEvery    = 30 * time.Second
	settingsFile  = "sharing.json"
	listenProblem = "miko couldn't listen on this PC's Tailscale address: %v"
)

type Options struct {
	Home   string
	Port   string
	Read   func(ctx context.Context) tailnet.Node
	Listen func(address string) (net.Listener, error)
}

type Service struct {
	options   Options
	mutex     sync.Mutex
	handler   http.Handler
	on        bool
	node      tailnet.Node
	listening string
	server    *http.Server
	problem   string
	closed    bool
}

type savedSettings struct {
	On bool `json:"on"`
}

func Open(options Options) *Service {
	if options.Read == nil {
		options.Read = tailnet.Read
	}
	if options.Listen == nil {
		options.Listen = func(address string) (net.Listener, error) { return net.Listen("tcp", address) }
	}
	return &Service{options: options, on: readSaved(options.Home).On}
}

func readSaved(home string) savedSettings {
	var saved savedSettings
	content, err := os.ReadFile(settingsPath(home))
	if err != nil {
		return saved
	}
	if err := json.Unmarshal(content, &saved); err != nil {
		log.Printf("read %s: %v", settingsFile, err)
	}
	return saved
}

func settingsPath(home string) string {
	return filepath.Join(home, settingsFile)
}

func (service *Service) Serve(handler http.Handler) {
	service.mutex.Lock()
	service.handler = handler
	service.mutex.Unlock()
	go service.check(context.Background())
}

func (service *Service) Status(ctx context.Context) api.Sharing {
	service.check(ctx)
	return service.snapshot()
}

func (service *Service) Set(ctx context.Context, on bool) (api.Sharing, error) {
	content, _ := json.Marshal(savedSettings{On: on})
	if err := os.WriteFile(settingsPath(service.options.Home), content, 0o600); err != nil {
		return api.Sharing{}, fmt.Errorf("save sharing: %w", err)
	}
	service.mutex.Lock()
	service.on = on
	service.mutex.Unlock()
	return service.Status(ctx), nil
}

func (service *Service) Hosts() []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.server == nil {
		return nil
	}
	return []string{service.node.Name, service.node.IPv4}
}

func (service *Service) Watch(ctx context.Context) {
	ticker := time.NewTicker(CheckEvery)
	defer ticker.Stop()
	for {
		service.check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (service *Service) Close() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.closed = true
	service.stopListening()
}

func (service *Service) check(ctx context.Context) {
	node := service.options.Read(ctx)
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.node = node
	if service.closed || !service.on || node.State != tailnet.Ready || service.handler == nil {
		service.stopListening()
		service.problem = ""
		return
	}
	address := net.JoinHostPort(node.IPv4, service.options.Port)
	if service.server != nil && service.listening == address {
		return
	}
	service.stopListening()
	service.startListening(address)
}

func (service *Service) startListening(address string) {
	listener, err := service.options.Listen(address)
	if err != nil {
		service.problem = fmt.Sprintf(listenProblem, err)
		return
	}
	server := &http.Server{Handler: service.handler, ReadHeaderTimeout: 10 * time.Second}
	service.server, service.listening, service.problem = server, address, ""
	go serve(server, listener)
}

func serve(server *http.Server, listener net.Listener) {
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("serve on the tailnet: %v", err)
	}
}

func (service *Service) stopListening() {
	if service.server == nil {
		return
	}
	service.server.Close()
	service.server, service.listening = nil, ""
}

func (service *Service) snapshot() api.Sharing {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	sharing := api.Sharing{Tailscale: api.TailscaleState(service.node.State), On: service.on, Problem: service.problem}
	if service.server != nil {
		sharing.Address = "http://" + net.JoinHostPort(service.node.Name, service.options.Port)
	}
	return sharing
}
