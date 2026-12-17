package inbox

import (
	"context"
	"strings"
	"sync"
	"time"
)

const (
	Trigger      = "updates from your tasks, threads and runs"
	DefaultDelay = 15 * time.Second
	wakeHeading  = "Updates from your tasks, threads and runs:\n"
)

type Options struct {
	Delay      time.Duration
	MainChat   func(ctx context.Context, botID string) (string, error)
	IsRunning  func(sessionID string) bool
	StartTurn  func(ctx context.Context, sessionID string, trigger string, text string)
	AfterFunc  func(delay time.Duration, run func()) func() bool
	Background func() context.Context
}

type Service struct {
	options Options
	mutex   sync.Mutex
	waking  map[string][]string
	quiet   map[string][]string
	timers  map[string]func() bool
}

func NewService(options Options) *Service {
	if options.Delay == 0 {
		options.Delay = DefaultDelay
	}
	if options.AfterFunc == nil {
		options.AfterFunc = func(delay time.Duration, run func()) func() bool { return time.AfterFunc(delay, run).Stop }
	}
	if options.Background == nil {
		options.Background = context.Background
	}
	return &Service{options: options, waking: map[string][]string{}, quiet: map[string][]string{}, timers: map[string]func() bool{}}
}

func (service *Service) Wake(botID string, event string) {
	if service == nil || strings.TrimSpace(event) == "" {
		return
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.waking[botID] = append(service.waking[botID], strings.TrimSpace(event))
	service.scheduleLocked(botID)
}

func (service *Service) Note(botID string, event string) {
	if service == nil || strings.TrimSpace(event) == "" {
		return
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.quiet[botID] = append(service.quiet[botID], strings.TrimSpace(event))
}

func (service *Service) TakeNotes(botID string) []string {
	if service == nil {
		return nil
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	notes := service.quiet[botID]
	delete(service.quiet, botID)
	return notes
}

func (service *Service) scheduleLocked(botID string) {
	if _, waiting := service.timers[botID]; waiting {
		return
	}
	service.timers[botID] = service.options.AfterFunc(service.options.Delay, func() { service.deliver(botID) })
}

func (service *Service) deliver(botID string) {
	ctx := service.options.Background()
	sessionID, err := service.options.MainChat(ctx, botID)
	service.mutex.Lock()
	delete(service.timers, botID)
	if err != nil {
		delete(service.waking, botID)
		service.mutex.Unlock()
		return
	}
	if service.options.IsRunning(sessionID) {
		service.scheduleLocked(botID)
		service.mutex.Unlock()
		return
	}
	events := append(service.quiet[botID], service.waking[botID]...)
	delete(service.quiet, botID)
	delete(service.waking, botID)
	service.mutex.Unlock()
	if len(events) == 0 {
		return
	}
	service.options.StartTurn(ctx, sessionID, Trigger, wakeText(events))
}

func wakeText(events []string) string {
	return wakeHeading + "- " + strings.Join(events, "\n- ") + "\n"
}
