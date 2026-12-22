package claude

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	harnessID       = "claude"
	harnessName     = "Claude Code"
	defaultCommand  = "claude"
	compactCommand  = "compact"
	defaultIdleStop = 10 * time.Minute
	idleCheckEvery  = time.Minute
)

var errUnknownSession = errors.New("unknown claude session")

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

type Claude struct {
	options  Options
	mutex    sync.Mutex
	sessions map[string]*session
	catalog  catalogCache
	limits   rateLimits
	closed   chan struct{}
	closing  sync.Once
}

func New(options Options) *Claude {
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
	claude := &Claude{options: options, sessions: map[string]*session{}, closed: make(chan struct{})}
	go claude.stopIdleProcesses()
	return claude
}

func (claude *Claude) ID() string {
	return harnessID
}

func (claude *Claude) CostUnit() string {
	return harness.UnitDollars
}

func (claude *Claude) CanSteer() bool {
	return true
}

func (claude *Claude) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	id := newUUID()
	claude.remember(newSession(claude, id, setup, false))
	return id, nil
}

func (claude *Claude) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	claude.mutex.Lock()
	defer claude.mutex.Unlock()
	if known, found := claude.sessions[harnessSessionID]; found {
		known.mutex.Lock()
		known.setup = setup
		known.mutex.Unlock()
		return nil
	}
	claude.sessions[harnessSessionID] = newSession(claude, harnessSessionID, setup, true)
	return nil
}

func (claude *Claude) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	current, err := claude.session(harnessSessionID)
	if err != nil {
		return err
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.selection = selection
	if current.process == nil || !current.process.alive() || current.current != nil {
		return nil
	}
	return current.applySelection(ctx, current.process)
}

func (claude *Claude) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	current, err := claude.session(harnessSessionID)
	if err != nil {
		return "", err
	}
	return current.run(ctx, promptContent(prompt))
}

func (claude *Claude) Steer(ctx context.Context, harnessSessionID string, text string) error {
	current, err := claude.session(harnessSessionID)
	if err != nil {
		return err
	}
	return current.steer(text)
}

func (claude *Claude) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	return nil
}

func (claude *Claude) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	if command != compactCommand {
		return fmt.Errorf("claude has no /%s command in miko", command)
	}
	current, err := claude.session(harnessSessionID)
	if err != nil {
		return err
	}
	_, err = current.run(ctx, "/"+compactCommand)
	return err
}

func (claude *Claude) Cancel(harnessSessionID string) error {
	current, err := claude.session(harnessSessionID)
	if err != nil {
		return nil
	}
	current.cancel(current.runningTurn())
	return nil
}

func (claude *Claude) Close(ctx context.Context) error {
	claude.closing.Do(func() { close(claude.closed) })
	for _, current := range claude.allSessions() {
		current.stopProcess(ctx)
		claude.forgetToolServer(current.id)
	}
	return nil
}

func (claude *Claude) remember(current *session) {
	claude.mutex.Lock()
	defer claude.mutex.Unlock()
	claude.sessions[current.id] = current
}

func (claude *Claude) session(id string) (*session, error) {
	claude.mutex.Lock()
	defer claude.mutex.Unlock()
	current, found := claude.sessions[id]
	if !found {
		return nil, fmt.Errorf("%w %s", errUnknownSession, id)
	}
	return current, nil
}

func (claude *Claude) allSessions() []*session {
	claude.mutex.Lock()
	defer claude.mutex.Unlock()
	all := make([]*session, 0, len(claude.sessions))
	for _, current := range claude.sessions {
		all = append(all, current)
	}
	return all
}

func (claude *Claude) emit(event harness.Event) {
	if claude.options.Listener != nil {
		claude.options.Listener(event)
	}
}

func (claude *Claude) forgetToolServer(sessionID string) {
	if claude.options.ForgetToolServer != nil {
		claude.options.ForgetToolServer(sessionID)
	}
}

func (claude *Claude) environment() []string {
	return cliEnvironment(os.Environ(), claude.options.Environment)
}

func (claude *Claude) command() (string, bool) {
	home, _ := os.UserHomeDir()
	return findCommand(claude.options.Command, home, runtime.GOOS)
}

func (claude *Claude) stopIdleProcesses() {
	ticker := time.NewTicker(idleCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-claude.closed:
			return
		case <-ticker.C:
			claude.stopIdleOnce()
		}
	}
}

func (claude *Claude) stopIdleOnce() {
	now := claude.options.Now()
	for _, current := range claude.allSessions() {
		if current.idleSince(now) >= claude.options.IdleStop {
			current.stopProcess(context.Background())
		}
	}
}

func promptContent(prompt harness.Prompt) any {
	if len(prompt.Images) == 0 {
		return prompt.Text
	}
	blocks := []map[string]any{{"type": "text", "text": prompt.Text}}
	for _, image := range prompt.Images {
		blocks = append(blocks, map[string]any{
			"type":   "image",
			"source": map[string]any{"type": "base64", "media_type": image.MimeType, "data": base64.StdEncoding.EncodeToString(image.Data)},
		})
	}
	return blocks
}

var unsafeCharacters = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func safeName(name string) string {
	return unsafeCharacters.ReplaceAllString(name, "_")
}

func ensureFolder(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	return nil
}
