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
	listenProblem = "miko couldn't listen on this PC's %s address: %v"
)

type Options struct {
	Home     string
	Port     string
	Read     func(ctx context.Context) tailnet.Node
	ReadHome func() string
	Listen   func(address string) (net.Listener, error)
}

type Service struct {
	options   Options
	mutex     sync.Mutex
	handler   http.Handler
	on        bool
	network   api.SharingNetwork
	node      tailnet.Node
	home      string
	listening string
	hosts     []string
	address   string
	server    *http.Server
	problem   string
	closed    bool
}

type savedSettings struct {
	On      bool               `json:"on"`
	Network api.SharingNetwork `json:"network,omitempty"`
}

func Open(options Options) *Service {
	if options.Read == nil {
		options.Read = tailnet.Read
	}
	if options.ReadHome == nil {
		options.ReadHome = ReadHomeAddress
	}
	if options.Listen == nil {
		options.Listen = func(address string) (net.Listener, error) { return net.Listen("tcp", address) }
	}
	saved := readSaved(options.Home)
	return &Service{options: options, on: saved.On, network: saved.Network}
}

func readSaved(home string) savedSettings {
	content, err := os.ReadFile(settingsPath(home))
	if err != nil {
		return savedSettings{Network: api.SharingHomeNetwork}
	}
	saved := savedSettings{Network: api.SharingTailscale}
	if err := json.Unmarshal(content, &saved); err != nil {
		log.Printf("read %s: %v", settingsFile, err)
	}
	if !knownNetwork(saved.Network) {
		saved.Network = api.SharingTailscale
	}
	return saved
}

func knownNetwork(network api.SharingNetwork) bool {
	return network == api.SharingHomeNetwork || network == api.SharingTailscale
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

func (service *Service) Set(ctx context.Context, request api.SharingRequest) (api.Sharing, error) {
	service.mutex.Lock()
	network := service.network
	service.mutex.Unlock()
	if knownNetwork(request.Network) {
		network = request.Network
	}
	content, _ := json.Marshal(savedSettings{On: request.On, Network: network})
	if err := os.WriteFile(settingsPath(service.options.Home), content, 0o600); err != nil {
		return api.Sharing{}, fmt.Errorf("save sharing: %w", err)
	}
	service.mutex.Lock()
	service.on, service.network = request.On, network
	service.mutex.Unlock()
	return service.Status(ctx), nil
}

func (service *Service) Hosts() []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.server == nil {
		return nil
	}
	return service.hosts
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

type listenTarget struct {
	ip    string
	name  string
	place string
}

func (service *Service) check(ctx context.Context) {
	node := service.options.Read(ctx)
	home := service.options.ReadHome()
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.node, service.home = node, home
	target, ready := service.target()
	if service.closed || !service.on || !ready || service.handler == nil {
		service.stopListening()
		service.problem = ""
		return
	}
	listening := net.JoinHostPort(target.ip, service.options.Port)
	if service.server != nil && service.listening == listening {
		return
	}
	service.stopListening()
	service.startListening(listening, target)
}

func (service *Service) target() (listenTarget, bool) {
	if service.network == api.SharingTailscale {
		node := service.node
		return listenTarget{ip: node.IPv4, name: node.Name, place: "Tailscale"}, node.State == tailnet.Ready
	}
	return listenTarget{ip: service.home, name: service.home, place: "home network"}, service.home != ""
}

func (service *Service) startListening(listening string, target listenTarget) {
	listener, err := service.options.Listen(listening)
	if err != nil {
		service.problem = fmt.Sprintf(listenProblem, target.place, err)
		return
	}
	server := &http.Server{Handler: service.handler, ReadHeaderTimeout: 10 * time.Second}
	service.server, service.listening, service.problem = server, listening, ""
	service.hosts = hostsOf(target)
	service.address = "http://" + net.JoinHostPort(target.name, service.options.Port)
	go serve(server, listener, target.place)
}

func hostsOf(target listenTarget) []string {
	if target.name == target.ip {
		return []string{target.ip}
	}
	return []string{target.name, target.ip}
}

func serve(server *http.Server, listener net.Listener, place string) {
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("serve phone access on the %s: %v", place, err)
	}
}

func (service *Service) stopListening() {
	if service.server == nil {
		return
	}
	service.server.Close()
	service.server, service.listening, service.hosts, service.address = nil, "", nil, ""
}

func (service *Service) snapshot() api.Sharing {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return api.Sharing{
		Network:     service.network,
		Tailscale:   api.TailscaleState(service.node.State),
		HomeAddress: service.home,
		On:          service.on,
		Address:     service.address,
		Problem:     service.problem,
	}
}
