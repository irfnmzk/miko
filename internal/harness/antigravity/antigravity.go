package antigravity

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	harnessID       = "antigravity"
	harnessName     = "Antigravity"
	defaultCommand  = "agy"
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

type Antigravity struct {
	options  Options
	starting sync.Mutex
	mutex    sync.Mutex
	process  *acp.Process
	lastUsed time.Time
	sessions map[string]*session
	byAgent  map[string]*session
	tier     string
	catalog  catalogCache
	closed   chan struct{}
	closing  sync.Once
}

func New(options Options) *Antigravity {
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
	antigravity := &Antigravity{options: options, sessions: map[string]*session{}, byAgent: map[string]*session{}, closed: make(chan struct{})}
	go antigravity.stopWhenIdle()
	return antigravity
}

func (antigravity *Antigravity) ID() string {
	return harnessID
}

func (antigravity *Antigravity) CostUnit() string {
	return harness.UnitTokens
}

func (antigravity *Antigravity) CanSteer() bool {
	return true
}

func (antigravity *Antigravity) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	id := hostcli.NewUUID()
	antigravity.remember(newSession(antigravity, id, setup))
	return id, nil
}

func (antigravity *Antigravity) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	if known, found := antigravity.sessions[harnessSessionID]; found {
		known.updateSetup(setup)
		return nil
	}
	antigravity.sessions[harnessSessionID] = newSession(antigravity, harnessSessionID, setup)
	return nil
}

func (antigravity *Antigravity) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	current, err := antigravity.session(harnessSessionID)
	if err != nil {
		return err
	}
	current.configure(selection)
	return nil
}

func (antigravity *Antigravity) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	current, err := antigravity.session(harnessSessionID)
	if err != nil {
		return "", err
	}
	return current.prompt(ctx, promptBlocks(prompt))
}

func (antigravity *Antigravity) Steer(ctx context.Context, harnessSessionID string, text string) error {
	current, err := antigravity.session(harnessSessionID)
	if err != nil {
		return err
	}
	return current.steer(text)
}

func (antigravity *Antigravity) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	return nil
}

func (antigravity *Antigravity) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	return fmt.Errorf("antigravity has no /%s command in miko", command)
}

func (antigravity *Antigravity) Cancel(harnessSessionID string) error {
	current, err := antigravity.session(harnessSessionID)
	if err != nil {
		return nil
	}
	return current.cancel()
}

func (antigravity *Antigravity) Close(ctx context.Context) error {
	antigravity.closing.Do(func() { close(antigravity.closed) })
	antigravity.stopProcess(ctx)
	for _, current := range antigravity.allSessions() {
		antigravity.forgetToolServer(current.id)
	}
	return nil
}

func (antigravity *Antigravity) remember(current *session) {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	antigravity.sessions[current.id] = current
}

func (antigravity *Antigravity) session(id string) (*session, error) {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	current, found := antigravity.sessions[id]
	if !found {
		return nil, fmt.Errorf("unknown antigravity session %s", id)
	}
	return current, nil
}

func (antigravity *Antigravity) allSessions() []*session {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	all := make([]*session, 0, len(antigravity.sessions))
	for _, current := range antigravity.sessions {
		all = append(all, current)
	}
	return all
}

func (antigravity *Antigravity) bindAgentSession(agentSessionID string, current *session) {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	antigravity.byAgent[agentSessionID] = current
}

func (antigravity *Antigravity) sessionOfAgent(agentSessionID string) *session {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	return antigravity.byAgent[agentSessionID]
}

func (antigravity *Antigravity) rememberTier(tier string) {
	if tier == "" {
		return
	}
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	antigravity.tier = tier
}

func (antigravity *Antigravity) emit(event harness.Event) {
	if antigravity.options.Listener != nil {
		antigravity.options.Listener(event)
	}
}

func (antigravity *Antigravity) forgetToolServer(sessionID string) {
	if antigravity.options.ForgetToolServer != nil {
		antigravity.options.ForgetToolServer(sessionID)
	}
}

func (antigravity *Antigravity) touch() {
	antigravity.mutex.Lock()
	defer antigravity.mutex.Unlock()
	antigravity.lastUsed = antigravity.options.Now()
}

func (antigravity *Antigravity) stopWhenIdle() {
	ticker := time.NewTicker(idleCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-antigravity.closed:
			return
		case <-ticker.C:
			if antigravity.idleFor(antigravity.options.Now()) >= antigravity.options.IdleStop {
				antigravity.stopProcess(context.Background())
			}
		}
	}
}

func (antigravity *Antigravity) idleFor(now time.Time) time.Duration {
	antigravity.mutex.Lock()
	process, lastUsed := antigravity.process, antigravity.lastUsed
	antigravity.mutex.Unlock()
	if process == nil {
		return 0
	}
	for _, current := range antigravity.allSessions() {
		if current.answering() {
			return 0
		}
	}
	return now.Sub(lastUsed)
}

func promptBlocks(prompt harness.Prompt) []acp.ContentBlock {
	blocks := []acp.ContentBlock{{Type: "text", Text: prompt.Text}}
	for _, image := range prompt.Images {
		blocks = append(blocks, acp.ContentBlock{Type: "image", MimeType: image.MimeType, Data: base64.StdEncoding.EncodeToString(image.Data)})
	}
	return blocks
}
