package fleet

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/store"
)

var errSandboxGone = errors.New("the sandbox is gone")

type sandboxes struct {
	mutex       sync.Mutex
	open        map[string]*openSandbox
	failedJoins map[string]time.Time
	seen        map[string]bool
	setups      map[string]*sync.Mutex
	steps       map[string]string
	problems    map[string]string
}

type openSandbox struct {
	mutex sync.Mutex
	host  *computer.Host
	users int
	gone  atomic.Bool
}

func (open *openSandbox) release() {
	open.mutex.Lock()
	defer open.mutex.Unlock()
	open.users--
	if open.users == 0 {
		open.closeHost()
	}
}

func (open *openSandbox) closeHost() {
	if open.host != nil {
		open.host.Close()
		open.host = nil
	}
}

func (service *Service) OpenSandbox(ctx context.Context, computerID string) (*computer.Host, func(), error) {
	if !service.cloudOn() {
		return nil, nil, errCloudOff
	}
	open := service.sandboxFor(computerID)
	open.mutex.Lock()
	defer open.mutex.Unlock()
	if open.host != nil && open.gone.Load() {
		open.closeHost()
	}
	if open.host == nil {
		if !service.isConnected(computerID) && service.cloudStateOf(computerID).Step == "" {
			service.setCloudStep(computerID, wakingStep)
		}
		host, err := service.sandboxHost(ctx, computerID, &open.gone)
		if err != nil {
			service.finishCloudWake(computerID, err)
			return nil, nil, err
		}
		open.host = host
	}
	open.users++
	return open.host, sync.OnceFunc(open.release), nil
}

func (service *Service) sandboxFor(computerID string) *openSandbox {
	service.sandboxes.mutex.Lock()
	defer service.sandboxes.mutex.Unlock()
	open, found := service.sandboxes.open[computerID]
	if !found {
		open = &openSandbox{}
		service.sandboxes.open[computerID] = open
	}
	return open
}

func (service *Service) sandboxHost(ctx context.Context, computerID string, gone *atomic.Bool) (*computer.Host, error) {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return nil, err
	}
	if record.SandboxID != "" {
		host, err := service.reachSandbox(ctx, record, gone)
		if !errors.Is(err, errSandboxGone) {
			return host, err
		}
		log.Printf("computer %s: its sandbox is gone, starting a new one", computerID)
		service.tellBotsSandboxLost(ctx, computerID)
		if record, err = service.forgetSandbox(ctx, record); err != nil {
			return nil, err
		}
	}
	service.setCloudStep(computerID, newSandboxStep)
	if record, err = service.addSandbox(ctx, record); err != nil {
		return nil, err
	}
	return service.reachSandbox(ctx, record, gone)
}

func (service *Service) reachSandbox(ctx context.Context, record store.Computer, gone *atomic.Bool) (*computer.Host, error) {
	host, err := service.dialSandbox(ctx, record, gone)
	if err == nil || errors.Is(err, errSandboxGone) {
		return host, err
	}
	target, targetErr := service.sandboxTarget(record)
	if targetErr != nil {
		return nil, targetErr
	}
	hostKey, keyErr := computer.FetchHostKey(ctx, target)
	if keyErr != nil || hostKey == record.SandboxHostKey {
		return nil, cloudProblem(err)
	}
	log.Printf("computer %s: its sandbox was reset, its key is now %s", record.ID, fingerprint(hostKey))
	record.SandboxHostKey = hostKey
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
		return nil, err
	}
	return service.dialSandbox(ctx, record, gone)
}

func (service *Service) dialSandbox(ctx context.Context, record store.Computer, gone *atomic.Bool) (*computer.Host, error) {
	target, err := service.sandboxTarget(record)
	if err != nil {
		return nil, err
	}
	gone.Store(false)
	dial := target.Dial
	target.Dial = func(ctx context.Context) (net.Conn, error) {
		connection, err := dial(ctx)
		if err != nil && service.options.Cloud.IsGone(err) {
			gone.Store(true)
		}
		return connection, err
	}
	docker := service.options.Cloud.Docker
	host := computer.NewHost(&target, docker[0], docker[1:]...)
	err = host.Connect(ctx)
	if err == nil {
		return host, nil
	}
	host.Close()
	if gone.Load() {
		return nil, errSandboxGone
	}
	return nil, err
}

func (service *Service) forgetSandbox(ctx context.Context, record store.Computer) (store.Computer, error) {
	service.dropTunnel(record.ID)
	record.SandboxID, record.SandboxAccount, record.SandboxHostKey = "", "", ""
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
		return record, err
	}
	return record, service.forgetHomesOn(ctx, record.ID)
}

func (service *Service) forgetHomesOn(ctx context.Context, computerID string) error {
	botIDs, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil {
		return err
	}
	for _, botID := range botIDs {
		service.forgetRestored(botID)
	}
	return nil
}

func (service *Service) rememberFailedJoin(computerID string) {
	service.sandboxes.mutex.Lock()
	defer service.sandboxes.mutex.Unlock()
	service.sandboxes.failedJoins[computerID] = service.options.Now()
}

func (service *Service) failedToJoinRecently(computerID string) bool {
	service.sandboxes.mutex.Lock()
	defer service.sandboxes.mutex.Unlock()
	failedAt, failed := service.sandboxes.failedJoins[computerID]
	return failed && service.options.Now().Sub(failedAt) < cloudRetryAfter
}

func (service *Service) closeSandbox(computerID string) {
	service.sandboxes.mutex.Lock()
	open := service.sandboxes.open[computerID]
	delete(service.sandboxes.open, computerID)
	service.sandboxes.mutex.Unlock()
	if open == nil {
		return
	}
	open.mutex.Lock()
	defer open.mutex.Unlock()
	open.closeHost()
}

func (service *Service) CloudComputerOf(ctx context.Context, folder string) (string, bool) {
	if !service.cloudOn() {
		return "", false
	}
	botID, found := computer.BotOfPath(service.options.HostRoot, folder)
	if !found {
		return "", false
	}
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" {
		return "", false
	}
	return computerID, service.isCloudComputer(computerID)
}
