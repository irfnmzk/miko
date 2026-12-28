package fleet

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const containerNamePrefix = "miko-computer-"

var errLocalOff = fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("This server doesn't run computers itself. Ask for a computer on another machine."))

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store        *store.Store
	Publisher    Publisher
	Home         string
	HostRoot     string
	LocalCommand string
	BuiltInName  string
	LocalOff     bool
	ThisPC       bool
	PCRoot       string
	PCBase       string
	Image        string
	LocalImage   bool
	PublicURL    string
	Cloud        *Cloud
	IdleAfter    time.Duration
	Now          func() time.Time
}

type Service struct {
	options   Options
	sessions  *session.Service
	mutex     sync.Mutex
	computers map[string]*computer.Computer
	moves     map[string]api.BotMove
	tunnels   tunnels
	sandboxes sandboxes
	refusals  map[string]string
	hooks     hooks
	saves     saves
	copies    copies
	watching  context.Context
	stopWatch context.CancelFunc
}

type hooks struct {
	desktopChanged computer.DesktopListener
	keepAwake      computer.KeepAwake
	botBusy        func(ctx context.Context, botID string) bool
	botChanged     func(ctx context.Context, botID string)
	stopBot        func(ctx context.Context, botID string) error
}

func New(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Image == "" {
		options.Image = computer.Image()
	}
	if options.LocalCommand == "" {
		options.LocalCommand = "docker"
	}
	watching, stopWatch := context.WithCancel(context.Background())
	return &Service{options: options, computers: map[string]*computer.Computer{}, moves: map[string]api.BotMove{}, tunnels: tunnels{waiting: map[string]*tunnel{}}, sandboxes: sandboxes{open: map[string]*openSandbox{}, failedJoins: map[string]time.Time{}, seen: map[string]bool{}, setups: map[string]*sync.Mutex{}, steps: map[string]string{}, problems: map[string]string{}}, refusals: map[string]string{}, saves: newSaves(), copies: newCopies(), watching: watching, stopWatch: stopWatch}
}

func (service *Service) SetSessions(sessions *session.Service) {
	service.sessions = sessions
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

func (service *Service) SetBotStopper(stop func(ctx context.Context, botID string) error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.hooks.stopBot = stop
}

func (service *Service) Open(ctx context.Context) error {
	if service.options.ThisPC {
		if err := service.options.Store.EnsureThisPC(ctx, service.options.Now()); err != nil {
			return err
		}
	}
	if service.cloudOn() {
		if err := service.options.Store.EnsureCloudMachine(ctx, service.options.Now()); err != nil {
			return err
		}
	}
	if service.options.LocalOff {
		return nil
	}
	if err := service.options.Store.EnsureLocalMachine(ctx, service.options.LocalCommand, service.options.Now()); err != nil {
		return err
	}
	go service.CheckMachine(service.watching, store.LocalMachineID)
	go service.prepareImages(service.watching)
	return nil
}

func (service *Service) LocalOn() bool {
	return !service.options.LocalOff
}

func (service *Service) computerOfBot(ctx context.Context, botID string) (*computer.Computer, error) {
	if service.isMoving(botID) {
		return nil, fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("your computer is moving to another machine"))
	}
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return nil, fmt.Errorf("find the computer of bot %s: %w", botID, err)
	}
	if computerID == "" {
		return nil, computer.ErrNoComputer
	}
	return service.computer(ctx, computerID)
}

func (service *Service) workingComputer(ctx context.Context, botID string) (*computer.Computer, error) {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return nil, err
	}
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return nil, err
	}
	if err := service.ensureCloudAwake(ctx, computerID, target); err != nil {
		return nil, err
	}
	if err := service.ensureRestored(ctx, botID, computerID, target); err != nil {
		return nil, err
	}
	return target, nil
}

func (service *Service) computer(ctx context.Context, computerID string) (*computer.Computer, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if opened, found := service.computers[computerID]; found {
		return opened, nil
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return nil, fmt.Errorf("find computer %s: %w", computerID, err)
	}
	options, err := service.computerOptions(ctx, record)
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

func (service *Service) computerOptions(ctx context.Context, record store.Computer) (computer.Options, error) {
	if record.PC() {
		return service.pcOptions(record)
	}
	if record.Standalone() {
		return service.standaloneOptions(record)
	}
	if onCloud(record) {
		return service.cloudOptions(record)
	}
	machine, err := service.options.Store.Machine(ctx, record.MachineID)
	if err != nil {
		return computer.Options{}, fmt.Errorf("find machine of computer %s: %w", record.ID, err)
	}
	if machine.Kind == string(api.MachineLocal) && service.options.LocalOff {
		return computer.Options{}, errLocalOff
	}
	name := service.containerName(record)
	options := computer.Options{
		Command: machine.Runtime, Image: service.options.Image, LocalImage: service.options.LocalImage,
		Name: name, Volume: name + "-home", Network: name + "-network", HostRoot: service.options.HostRoot,
		CPUs: record.CPUs, MemoryMB: record.MemoryMB, IdleAfter: service.options.IdleAfter, Now: service.options.Now,
		BeforeStop: func(ctx context.Context) bool { return service.saveDirtyOn(ctx, record.ID) },
	}
	if machine.Kind == string(api.MachineLocal) {
		options.Command = service.options.LocalCommand
		return options, nil
	}
	target, err := service.sshTarget(machine)
	if err != nil {
		return computer.Options{}, err
	}
	options.SSH = &target
	return options, nil
}

func (service *Service) sshTarget(machine store.Machine) (computer.SSHTarget, error) {
	signer, err := service.signer()
	if err != nil {
		return computer.SSHTarget{}, err
	}
	return computer.SSHTarget{Host: machine.Host, Port: machine.Port, User: machine.Username, HostKey: machine.HostKey, Signer: signer}, nil
}

func (service *Service) containerName(record store.Computer) string {
	if record.ID == store.BuiltInComputerID {
		return service.options.BuiltInName
	}
	return ContainerName(record.ID)
}

func ContainerName(computerID string) string {
	return containerNamePrefix + computerID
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
	opened := service.forgetLocked(computerID)
	service.mutex.Unlock()
	if opened != nil {
		opened.Close()
	}
}

func (service *Service) forgetLocked(computerID string) *computer.Computer {
	opened := service.computers[computerID]
	delete(service.computers, computerID)
	return opened
}

func (service *Service) opened() []*computer.Computer {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	opened := make([]*computer.Computer, 0, len(service.computers))
	for _, each := range service.computers {
		opened = append(opened, each)
	}
	return opened
}

func (service *Service) Close() {
	service.stopWatch()
	for _, each := range service.opened() {
		each.Close()
	}
}

func (service *Service) StopLocal(ctx context.Context) error {
	if service.options.LocalOff {
		return nil
	}
	records, err := service.options.Store.ComputersOnMachine(ctx, store.LocalMachineID)
	if err != nil {
		return err
	}
	stopped := []error{}
	for _, record := range records {
		service.mutex.Lock()
		opened, found := service.computers[record.ID]
		service.mutex.Unlock()
		if found {
			stopped = append(stopped, opened.Stop(ctx))
		}
	}
	return errors.Join(stopped...)
}

func (service *Service) publishChanged() {
	if service.options.Publisher != nil {
		service.options.Publisher.Publish(api.Event{Type: api.EventComputersChanged})
	}
}

func describe(err error) string {
	if message, known := problem.Message(err); known {
		return message
	}
	return err.Error()
}
