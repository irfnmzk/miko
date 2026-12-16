package fleet

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net"
	"strings"
	"sync"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const deviceUser = "miko"

var (
	ErrUnknownDevice = errors.New("unknown device token")
	errDeviceOffline = problem.New("This device isn't connected. Open the miko desktop app on it.")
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

func (service *Service) CreateDevice(ctx context.Context, request api.CreateDeviceRequest) (api.DeviceComputer, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len([]rune(name)) > maxComputerName {
		return api.DeviceComputer{}, problem.New("Give the computer a name under 60 characters.")
	}
	hostKey := strings.TrimSpace(request.HostKey)
	if fingerprint(hostKey) == "" {
		return api.DeviceComputer{}, problem.New("The desktop app sent no key. Update the app and try again.")
	}
	serverKey, err := service.publicKey()
	if err != nil {
		return api.DeviceComputer{}, err
	}
	token, err := deviceToken()
	if err != nil {
		return api.DeviceComputer{}, err
	}
	now := service.options.Now()
	record := store.Computer{
		ID: newID(), Name: name, Kind: string(api.ComputerDevice), Username: deviceUser,
		HostKey: hostKey, Runtime: "docker", TokenHash: hashToken(token), CreatedAt: now, UpdatedAt: now,
	}
	if err := service.options.Store.CreateComputer(ctx, record); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return api.DeviceComputer{}, problem.New("Another computer already has that name.")
		}
		return api.DeviceComputer{}, err
	}
	adopted := service.adoptStrandedBots(ctx, record.ID)
	service.publishChanged()
	return api.DeviceComputer{Computer: toAPI(record, adopted), Token: token, ServerKey: serverKey}, nil
}

func (service *Service) DeviceOf(ctx context.Context, token string) (string, error) {
	record, err := service.options.Store.ComputerByToken(ctx, hashToken(token))
	if errors.Is(err, store.ErrNotFound) || (err == nil && record.Kind != string(api.ComputerDevice)) {
		return "", ErrUnknownDevice
	}
	if err != nil {
		return "", err
	}
	return record.ID, nil
}

func (service *Service) ServeDevice(ctx context.Context, computerID string, connection net.Conn) {
	arrived := &tunnel{connection: connection, closed: make(chan struct{})}
	service.tunnels.mutex.Lock()
	previous := service.tunnels.waiting[computerID]
	service.tunnels.waiting[computerID] = arrived
	service.tunnels.mutex.Unlock()
	if previous != nil {
		previous.close()
	}
	service.forget(computerID)
	service.publishChanged()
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
}

func (service *Service) dialDevice(computerID string) func(ctx context.Context) (net.Conn, error) {
	return func(ctx context.Context) (net.Conn, error) {
		service.tunnels.mutex.Lock()
		defer service.tunnels.mutex.Unlock()
		open := service.tunnels.waiting[computerID]
		if open == nil {
			return nil, errDeviceOffline
		}
		if open.taken {
			open.close()
			delete(service.tunnels.waiting, computerID)
			return nil, errDeviceOffline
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

func deviceToken() (string, error) {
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
