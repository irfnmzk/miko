package fleet

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	agentUser    = "miko"
	joinLifetime = time.Hour
)

var (
	ErrUnknownComputer = errors.New("unknown computer token")
	ErrOldAgent        = errors.New("this computer's image is too old or too new for this miko")
	ErrNoLimits        = errors.New("this computer runs without a CPU or memory limit; start it with --cpus and --memory")
	errNotConnected    = problem.New("This computer isn't connected. Check that its container is running.")
)

type tunnels struct {
	mutex   sync.Mutex
	waiting map[string]*tunnel
}

type tunnel struct {
	connection net.Conn
	taken      bool
	closed     chan struct{}
	closeOnce  sync.Once
}

func (open *tunnel) close() {
	open.closeOnce.Do(func() {
		open.connection.Close()
		close(open.closed)
	})
}

type watchedConnection struct {
	net.Conn
	owner *tunnel
}

func (watched watchedConnection) Close() error {
	watched.owner.close()
	return nil
}

func (service *Service) standaloneOptions(record store.Computer) (computer.Options, error) {
	signer, err := service.signer()
	if err != nil {
		return computer.Options{}, err
	}
	target := computer.SSHTarget{Host: record.Name, User: agentUser, HostKey: record.HostKey, Signer: signer, Dial: service.dialComputer(record.ID)}
	return computer.Options{SSH: &target, Standalone: true, HostRoot: service.options.HostRoot, Now: service.options.Now}, nil
}

func (service *Service) CreateStandalone(ctx context.Context, name string, server string) (api.StandaloneJoin, error) {
	if err := checkComputerName(name); err != nil {
		return api.StandaloneJoin{}, err
	}
	if _, err := service.serverFor(server); err != nil {
		return api.StandaloneJoin{}, err
	}
	if _, err := service.options.Store.ComputerByName(ctx, name); err == nil {
		return api.StandaloneJoin{}, problem.New(fmt.Sprintf("A computer named %s already exists.", name))
	}
	now := service.options.Now()
	record := store.Computer{ID: newID(), OwnerID: member.CurrentID(ctx), Name: name, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateComputer(ctx, record); err != nil {
		return api.StandaloneJoin{}, err
	}
	service.publishChanged()
	return service.joinFor(ctx, record, server)
}

func (service *Service) NewJoinToken(ctx context.Context, computerID string, server string) (api.StandaloneJoin, error) {
	record, err := service.ownComputer(ctx, computerID)
	if err != nil {
		return api.StandaloneJoin{}, err
	}
	if !record.Standalone() {
		return api.StandaloneJoin{}, problem.New("Only a standalone computer joins with a token.")
	}
	return service.joinFor(ctx, record, server)
}

func (service *Service) joinFor(ctx context.Context, record store.Computer, server string) (api.StandaloneJoin, error) {
	server, err := service.serverFor(server)
	if err != nil {
		return api.StandaloneJoin{}, err
	}
	token, err := service.newJoinToken(ctx, record)
	if err != nil {
		return api.StandaloneJoin{}, err
	}
	summary, err := service.summary(ctx, record)
	if err != nil {
		return api.StandaloneJoin{}, err
	}
	launch := service.launchFor(record, server, token)
	return api.StandaloneJoin{
		Computer: summary, JoinToken: token, ExpiresAt: service.options.Now().Add(joinLifetime).UTC().Format(time.RFC3339),
		Docker: launch.docker(), Podman: launch.podman(), Kubernetes: launch.kubernetes(),
	}, nil
}

func (service *Service) newJoinToken(ctx context.Context, record store.Computer) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	record.JoinHash = hashToken(token)
	record.JoinExpiresAt = service.options.Now().Add(joinLifetime)
	record.UpdatedAt = service.options.Now()
	return token, service.options.Store.UpdateComputer(ctx, record)
}

func (service *Service) launchFor(record store.Computer, server string, token string) launchSettings {
	launch := launchSettings{name: record.Name, volume: ContainerName(record.ID) + "-home", server: server, token: token, image: service.options.Image, cpus: 2, memoryMB: 4096}
	if record.CPUs > 0 && record.MemoryMB > 0 {
		launch.cpus, launch.memoryMB = record.CPUs, record.MemoryMB
	}
	return launch
}

func (service *Service) ImageUpdate(ctx context.Context, computerID string, server string) (api.ImageUpdate, error) {
	record, err := service.ownComputer(ctx, computerID)
	if err != nil {
		return api.ImageUpdate{}, err
	}
	if !record.Standalone() {
		return api.ImageUpdate{}, problem.New("Only a standalone computer is updated by hand.")
	}
	server, err = service.serverFor(server)
	if err != nil {
		return api.ImageUpdate{}, err
	}
	launch := service.launchFor(record, server, "")
	return api.ImageUpdate{
		Image: service.options.Image, Docker: launch.containerUpdate("docker"),
		Podman: launch.containerUpdate("podman"), Kubernetes: launch.kubernetesUpdate(),
	}, nil
}

var errNoPublicAddress = problem.New("Standalone computers connect from outside your network, so miko needs a public https address. Start miko with --url https://… or open it at that address, then try again.")

func (service *Service) serverFor(pageOrigin string) (string, error) {
	if service.options.PublicURL != "" {
		return checkServer(service.options.PublicURL)
	}
	return checkServer(pageOrigin)
}

func checkServer(server string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(server), "/"))
	if err != nil || parsed.Host == "" || parsed.Scheme != "https" || isInsideNetwork(parsed.Hostname()) {
		return "", errNoPublicAddress
	}
	return "https://" + parsed.Host, nil
}

func isInsideNetwork(host string) bool {
	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") || strings.HasSuffix(lower, ".local") {
		return true
	}
	address := net.ParseIP(lower)
	return address != nil && (address.IsLoopback() || address.IsPrivate() || address.IsLinkLocalUnicast() || address.IsUnspecified())
}

func (service *Service) Join(ctx context.Context, request api.JoinComputerRequest) (api.JoinComputerResponse, error) {
	if request.Protocol != agent.Protocol {
		return api.JoinComputerResponse{}, ErrOldAgent
	}
	record, err := service.options.Store.ComputerByJoinToken(ctx, hashToken(request.Token))
	if err != nil || service.options.Now().After(record.JoinExpiresAt) {
		return api.JoinComputerResponse{}, ErrUnknownComputer
	}
	hostKey := strings.TrimSpace(request.HostKey)
	if fingerprint(hostKey) == "" {
		return api.JoinComputerResponse{}, problem.New("The computer sent no key.")
	}
	serverKey, err := service.publicKey()
	if err != nil {
		return api.JoinComputerResponse{}, err
	}
	token, err := randomToken()
	if err != nil {
		return api.JoinComputerResponse{}, err
	}
	record.HostKey = hostKey
	record.TokenHash = hashToken(token)
	record.JoinHash = ""
	record.JoinExpiresAt = time.Time{}
	record.AgentImage = request.Image
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
		return api.JoinComputerResponse{}, err
	}
	service.dropTunnel(record.ID)
	if !onCloud(record) {
		service.forget(record.ID)
	}
	service.publishChanged()
	return api.JoinComputerResponse{ComputerID: record.ID, Token: token, ServerKey: serverKey}, nil
}

type AgentReport struct {
	Protocol int
	Image    string
	HostKey  string
	CPUs     float64
	MemoryMB int
}

func (service *Service) ComputerOfToken(ctx context.Context, token string, report AgentReport) (string, error) {
	record, err := service.options.Store.ComputerByToken(ctx, hashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return "", ErrUnknownComputer
	}
	if err != nil {
		return "", err
	}
	if report.Protocol != agent.Protocol {
		return "", ErrOldAgent
	}
	if !record.PC() && !onCloud(record) && (report.CPUs <= 0 || report.MemoryMB <= 0) {
		service.refuse(record.ID, ErrNoLimits.Error())
		return "", ErrNoLimits
	}
	service.refuse(record.ID, "")
	if err := service.saveReport(ctx, record, report); err != nil {
		return "", err
	}
	return record.ID, nil
}

func (service *Service) saveReport(ctx context.Context, record store.Computer, report AgentReport) error {
	keyChanged := hostKeyChanged(record.HostKey, report.HostKey)
	if !keyChanged && record.AgentImage == report.Image && record.CPUs == report.CPUs && record.MemoryMB == report.MemoryMB {
		return nil
	}
	if keyChanged {
		log.Printf("computer %s now serves host key %s", record.ID, fingerprint(report.HostKey))
		record.HostKey = strings.TrimSpace(report.HostKey)
	}
	record.AgentImage, record.CPUs, record.MemoryMB = report.Image, report.CPUs, report.MemoryMB
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
		return fmt.Errorf("save computer %s: %w", record.ID, err)
	}
	return nil
}

func hostKeyChanged(saved string, reported string) bool {
	reportedPrint := fingerprint(reported)
	return reportedPrint != "" && reportedPrint != fingerprint(saved)
}

func (service *Service) refuse(computerID string, reason string) {
	service.mutex.Lock()
	changed := service.refusals[computerID] != reason
	if reason == "" {
		delete(service.refusals, computerID)
	} else {
		service.refusals[computerID] = reason
	}
	service.mutex.Unlock()
	if changed {
		service.publishChanged()
	}
}

func (service *Service) refusal(computerID string) string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.refusals[computerID]
}

func (service *Service) ServeComputer(ctx context.Context, computerID string, connection net.Conn) {
	arrived := &tunnel{connection: connection, closed: make(chan struct{})}
	cloud := service.isCloudComputer(computerID)
	service.mutex.Lock()
	if !cloud {
		if opened := service.forgetLocked(computerID); opened != nil {
			opened.Close()
		}
	}
	service.tunnels.mutex.Lock()
	previous := service.tunnels.waiting[computerID]
	service.tunnels.waiting[computerID] = arrived
	service.tunnels.mutex.Unlock()
	service.mutex.Unlock()
	if previous != nil {
		previous.close()
	}
	if cloud {
		go service.watchCloudComputer(computerID)
	}
	service.publishChanged()
	go service.holdPCConnection(computerID)
	select {
	case <-arrived.closed:
	case <-ctx.Done():
		arrived.close()
	}
	service.tunnels.mutex.Lock()
	if service.tunnels.waiting[computerID] == arrived {
		delete(service.tunnels.waiting, computerID)
	}
	service.tunnels.mutex.Unlock()
	service.publishChanged()
}

func (service *Service) isConnected(computerID string) bool {
	service.tunnels.mutex.Lock()
	defer service.tunnels.mutex.Unlock()
	_, connected := service.tunnels.waiting[computerID]
	return connected
}

func (service *Service) dialComputer(computerID string) func(ctx context.Context) (net.Conn, error) {
	return func(ctx context.Context) (net.Conn, error) {
		service.tunnels.mutex.Lock()
		defer service.tunnels.mutex.Unlock()
		open := service.tunnels.waiting[computerID]
		if open == nil {
			return nil, errNotConnected
		}
		if open.taken {
			log.Printf("computer %s: its tunnel was already in use, closing it", computerID)
			open.close()
			delete(service.tunnels.waiting, computerID)
			return nil, errNotConnected
		}
		open.taken = true
		return watchedConnection{Conn: open.connection, owner: open}, nil
	}
}

func (service *Service) dropTunnel(computerID string) {
	service.tunnels.mutex.Lock()
	open := service.tunnels.waiting[computerID]
	delete(service.tunnels.waiting, computerID)
	service.tunnels.mutex.Unlock()
	if open != nil {
		open.close()
	}
}

func randomToken() (string, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}

func hashToken(token string) string {
	if token == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
