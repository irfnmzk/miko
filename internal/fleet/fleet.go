package fleet

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const remoteNamePrefix = "miko-computer-"

var errBuiltInOff = fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("This server doesn't run a computer itself. Move the bot to a computer in Settings → Computers."))

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store          *store.Store
	Publisher      Publisher
	Home           string
	HostRoot       string
	BuiltInCommand string
	BuiltInName    string
	BuiltInOff     bool
	Now            func() time.Time
}

type Service struct {
	options   Options
	mutex     sync.Mutex
	computers map[string]*computer.Computer
	moves     map[string]api.BotMove
	tunnels   tunnels
	hooks     hooks
	watching  context.Context
	stopWatch context.CancelFunc
}

type hooks struct {
	desktopChanged computer.DesktopListener
	keepAwake      computer.KeepAwake
	botBusy        func(ctx context.Context, botID string) bool
	botChanged     func(ctx context.Context, botID string)
}

func New(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	watching, stopWatch := context.WithCancel(context.Background())
	return &Service{options: options, computers: map[string]*computer.Computer{}, moves: map[string]api.BotMove{}, tunnels: tunnels{waiting: map[string]*tunnel{}}, watching: watching, stopWatch: stopWatch}
}

func (service *Service) SetDesktopListener(listener computer.DesktopListener) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.hooks.desktopChanged = listener
}

func (service *Service) SetKeepAwake(keepAwake computer.KeepAwake) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.hooks.keepAwake = keepAwake
}

func (service *Service) SetBotHooks(busy func(ctx context.Context, botID string) bool, changed func(ctx context.Context, botID string)) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.hooks.botBusy = busy
	service.hooks.botChanged = changed
}

func (service *Service) StartBuiltIn() {
	if service.options.BuiltInOff {
		return
	}
	service.computer(context.Background(), store.BuiltInComputerID)
}

func (service *Service) BuiltInOn() bool {
	return !service.options.BuiltInOff
}

func (service *Service) DefaultComputer(ctx context.Context) string {
	if service.BuiltInOn() {
		return store.BuiltInComputerID
	}
	records, err := service.options.Store.Computers(ctx)
	if err != nil {
		return store.BuiltInComputerID
	}
	for _, record := range records {
		if record.ID != store.BuiltInComputerID {
			return record.ID
		}
	}
	return store.BuiltInComputerID
}

func (service *Service) computerOfBot(ctx context.Context, botID string) (*computer.Computer, error) {
	if service.isMoving(botID) {
		return nil, fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("your computer is moving to another machine"))
	}
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return nil, fmt.Errorf("find the computer of bot %s: %w", botID, err)
	}
	return service.computer(ctx, computerID)
}

func (service *Service) computer(ctx context.Context, computerID string) (*computer.Computer, error) {
	if computerID == store.BuiltInComputerID && service.options.BuiltInOff {
		return nil, errBuiltInOff
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if opened, found := service.computers[computerID]; found {
		return opened, nil
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return nil, fmt.Errorf("find computer %s: %w", computerID, err)
	}
	options, err := service.computerOptions(record)
	if err != nil {
		return nil, err
	}
	opened := computer.New(options)
	opened.SetDesktopListener(service.desktopChanged)
	opened.SetKeepAwake(service.keepAwakeOn(computerID))
	service.computers[computerID] = opened
	go opened.WatchDesktops(service.watching)
	return opened, nil
}

func (service *Service) computerOptions(record store.Computer) (computer.Options, error) {
	if record.Kind == string(api.ComputerBuiltIn) {
		name := service.options.BuiltInName
		return computer.Options{Command: service.options.BuiltInCommand, Name: name, Volume: name + "-home", Network: name + "-network", HostRoot: service.options.HostRoot}, nil
	}
	signer, err := service.signer()
	if err != nil {
		return computer.Options{}, err
	}
	name := ContainerName(record.ID)
	target := computer.SSHTarget{Host: record.Host, Port: record.Port, User: record.Username, HostKey: record.HostKey, Signer: signer}
	if record.Kind == string(api.ComputerDevice) {
		target.Dial = service.dialDevice(record.ID)
	}
	return computer.Options{SSH: &target, Command: record.Runtime, Name: name, Volume: name + "-home", Network: name + "-network", HostRoot: service.options.HostRoot}, nil
}

func ContainerName(computerID string) string {
	return remoteNamePrefix + computerID
}

func (service *Service) desktopChanged(botID string) {
	service.mutex.Lock()
	listener := service.hooks.desktopChanged
	service.mutex.Unlock()
	if listener != nil {
		listener(botID)
	}
}

func (service *Service) keepAwakeOn(computerID string) computer.KeepAwake {
	return func(ctx context.Context) []string {
		service.mutex.Lock()
		keepAwake := service.hooks.keepAwake
		service.mutex.Unlock()
		if keepAwake == nil {
			return nil
		}
		here := []string{}
		for _, botID := range keepAwake(ctx) {
			if found, err := service.options.Store.BotComputer(ctx, botID); err == nil && found == computerID {
				here = append(here, botID)
			}
		}
		return here
	}
}

func (service *Service) forget(computerID string) {
	service.mutex.Lock()
	opened, found := service.computers[computerID]
	delete(service.computers, computerID)
	service.mutex.Unlock()
	if found {
		opened.Close()
	}
}

func (service *Service) Close() {
	service.stopWatch()
	service.mutex.Lock()
	opened := make([]*computer.Computer, 0, len(service.computers))
	for _, each := range service.computers {
		opened = append(opened, each)
	}
	service.mutex.Unlock()
	for _, each := range opened {
		each.Close()
	}
}

func (service *Service) StopBuiltIn(ctx context.Context) error {
	if service.options.BuiltInOff {
		return nil
	}
	builtIn, err := service.computer(ctx, store.BuiltInComputerID)
	if err != nil {
		return err
	}
	return builtIn.Stop(ctx)
}
