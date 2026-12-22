package codex

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	harnessID       = "codex"
	harnessName     = "Codex"
	defaultCommand  = "codex"
	compactCommand  = "compact"
	defaultIdleStop = 10 * time.Minute
	idleCheckEvery  = time.Minute
	probeTimeout    = 30 * time.Second
)

type Options struct {
	Command          string
	Home             string
	Environment      []string
	Logs             io.Writer
	Listener         harness.Listener
	ToolServer       func(session machinetools.Session) harness.ToolServer
	ForgetToolServer func(sessionID string)
	IdleStop         time.Duration
	Now              func() time.Time
}

type Codex struct {
	options     Options
	starting    sync.Mutex
	mutex       sync.Mutex
	server      *appServer
	lastUsed    time.Time
	sessions    map[string]*session
	byThread    map[string]*session
	userServers []string
	catalog     catalogCache
	limits      rateLimits
	closed      chan struct{}
	closing     sync.Once
}

func New(options Options) *Codex {
	if options.Command == "" {
		options.Command = defaultCommand
	}
	if options.Logs == nil {
		options.Logs = io.Discard
	}
	if options.IdleStop == 0 {
		options.IdleStop = defaultIdleStop
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	codex := &Codex{options: options, sessions: map[string]*session{}, byThread: map[string]*session{}, closed: make(chan struct{})}
	go codex.stopWhenIdle()
	return codex
}

func (codex *Codex) ID() string {
	return harnessID
}

func (codex *Codex) CostUnit() string {
	return harness.UnitTokens
}

func (codex *Codex) CanSteer() bool {
	return true
}

func (codex *Codex) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	id := hostcli.NewUUID()
	codex.remember(newSession(codex, id, setup))
	return id, nil
}

func (codex *Codex) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	if known, found := codex.sessions[harnessSessionID]; found {
		known.updateSetup(setup)
		return nil
	}
	codex.sessions[harnessSessionID] = newSession(codex, harnessSessionID, setup)
	return nil
}

func (codex *Codex) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	current, err := codex.session(harnessSessionID)
	if err != nil {
		return err
	}
	current.configure(selection)
	return nil
}

func (codex *Codex) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	current, err := codex.session(harnessSessionID)
	if err != nil {
		return "", err
	}
	return current.prompt(ctx, promptInput(prompt))
}

func (codex *Codex) Steer(ctx context.Context, harnessSessionID string, text string) error {
	current, err := codex.session(harnessSessionID)
	if err != nil {
		return err
	}
	return current.steer(ctx, text)
}

func (codex *Codex) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	current, err := codex.session(harnessSessionID)
	if err != nil {
		return nil
	}
	return current.takeBackSteers()
}

func (codex *Codex) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	if command != compactCommand {
		return fmt.Errorf("codex has no /%s command in miko", command)
	}
	current, err := codex.session(harnessSessionID)
	if err != nil {
		return err
	}
	return current.compact(ctx)
}

func (codex *Codex) Cancel(harnessSessionID string) error {
	current, err := codex.session(harnessSessionID)
	if err != nil {
		return nil
	}
	current.interrupt()
	return nil
}

func (codex *Codex) Close(ctx context.Context) error {
	codex.closing.Do(func() { close(codex.closed) })
	codex.stopServer(ctx)
	for _, current := range codex.allSessions() {
		codex.forgetToolServer(current.id)
	}
	return nil
}

func (codex *Codex) remember(current *session) {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	codex.sessions[current.id] = current
}

func (codex *Codex) session(id string) (*session, error) {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	current, found := codex.sessions[id]
	if !found {
		return nil, fmt.Errorf("unknown codex session %s", id)
	}
	return current, nil
}

func (codex *Codex) allSessions() []*session {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	all := make([]*session, 0, len(codex.sessions))
	for _, current := range codex.sessions {
		all = append(all, current)
	}
	return all
}

func (codex *Codex) bindThread(threadID string, current *session) {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	codex.byThread[threadID] = current
}

func (codex *Codex) sessionOfThread(threadID string) *session {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	return codex.byThread[threadID]
}

func (codex *Codex) currentUserServers() []string {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	return append([]string{}, codex.userServers...)
}

func (codex *Codex) emit(event harness.Event) {
	if codex.options.Listener != nil {
		codex.options.Listener(event)
	}
}

func (codex *Codex) forgetToolServer(sessionID string) {
	if codex.options.ForgetToolServer != nil {
		codex.options.ForgetToolServer(sessionID)
	}
}

func (codex *Codex) touch() {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	codex.lastUsed = codex.options.Now()
}

func (codex *Codex) stopWhenIdle() {
	ticker := time.NewTicker(idleCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-codex.closed:
			return
		case <-ticker.C:
			if codex.idleFor(codex.options.Now()) >= codex.options.IdleStop {
				codex.stopServer(context.Background())
			}
		}
	}
}

func (codex *Codex) idleFor(now time.Time) time.Duration {
	codex.mutex.Lock()
	server, lastUsed := codex.server, codex.lastUsed
	codex.mutex.Unlock()
	if server == nil {
		return 0
	}
	for _, current := range codex.allSessions() {
		if current.answering() {
			return 0
		}
	}
	return now.Sub(lastUsed)
}

func (codex *Codex) stopServer(ctx context.Context) {
	codex.starting.Lock()
	defer codex.starting.Unlock()
	codex.mutex.Lock()
	server := codex.server
	codex.server = nil
	codex.byThread = map[string]*session{}
	codex.mutex.Unlock()
	if server != nil {
		server.stop(ctx)
	}
}

func promptInput(prompt harness.Prompt) []userInput {
	input := []userInput{{Type: inputTypeText, Text: prompt.Text}}
	for _, image := range prompt.Images {
		url := "data:" + image.MimeType + ";base64," + base64.StdEncoding.EncodeToString(image.Data)
		input = append(input, userInput{Type: inputTypeImage, URL: url})
	}
	return input
}
