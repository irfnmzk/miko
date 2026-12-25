package fleet

import (
	"context"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
)

type sandboxes struct {
	mutex       sync.Mutex
	open        map[string]*openSandbox
	failedJoins map[string]time.Time
}

type openSandbox struct {
	mutex sync.Mutex
	host  *computer.Host
	users int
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
	if open.host == nil {
		host, err := service.sandboxHost(ctx, computerID)
		if err != nil {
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

func (service *Service) sandboxHost(ctx context.Context, computerID string) (*computer.Host, error) {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return nil, err
	}
	if record.SandboxID == "" {
		if record, err = service.addSandbox(ctx, record); err != nil {
			return nil, err
		}
	}
	target, err := service.sandboxTarget(record)
	if err != nil {
		return nil, err
	}
	docker := service.options.Cloud.Docker
	return computer.NewHost(&target, docker[0], docker[1:]...), nil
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
