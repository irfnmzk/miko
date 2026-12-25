package kiro

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	hostAccountID    = ""
	sessionSeparator = "/"
	idleLimit        = 10 * time.Minute
	idleCheckEvery   = time.Minute
	checkKeyTimeout  = 20 * time.Second
)

var errAccountUnavailable = errors.New("the kiro account of this session can't be used now")

type Accounts struct {
	Place     func(ctx context.Context, owner string) (harness.Credential, error)
	Find      func(ctx context.Context, accountID string) (harness.Credential, bool)
	Exhausted func(ctx context.Context, accountID string)
	Keep      func(ctx context.Context, accountID string) (harness.Credential, bool)
}

type PoolOptions struct {
	Agent      Options
	DataRoot   string
	Accounts   Accounts
	MemoryRoot string
	Cloud      *Cloud
}

type Pool struct {
	options PoolOptions
	mutex   sync.Mutex
	agents  map[place]*Kiro
}

func NewPool(options PoolOptions) *Pool {
	if options.MemoryRoot == "" {
		options.MemoryRoot = defaultMemoryRoot
	}
	pool := &Pool{options: options, agents: map[place]*Kiro{}}
	pool.options.Agent.BeforeStart = pool.makeRoom
	if options.Cloud != nil {
		pool.options.Agent.Checks = &sync.Mutex{}
	}
	return pool
}

func (pool *Pool) ID() string {
	return harnessID
}

func (pool *Pool) CostUnit() string {
	return harness.UnitCredits
}

func (pool *Pool) Name() string {
	return harnessName
}

func (pool *Pool) Readiness(ctx context.Context) harness.Readiness {
	return pool.agentFor(harness.Credential{}).Readiness(ctx)
}

func (pool *Pool) Catalog(ctx context.Context) harness.Catalog {
	credential, err := pool.options.Accounts.Place(ctx, "")
	if err != nil {
		return harness.Catalog{ID: harnessID, Name: harnessName, Problem: err.Error()}
	}
	return pool.agentFor(credential).Catalog(ctx)
}

func (pool *Pool) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	placed, err := pool.options.Accounts.Place(ctx, setup.Owner)
	if err != nil {
		return "", err
	}
	where, credential, err := pool.placeFor(ctx, placed, setup.Cwd)
	if err != nil {
		return "", err
	}
	agentSessionID, err := pool.agentAt(where, credential).NewSession(ctx, setup)
	if err != nil {
		return "", err
	}
	return joinSessionID(where.String(), agentSessionID), nil
}

func (pool *Pool) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	agent, agentSessionID, err := pool.route(ctx, harnessSessionID)
	if err != nil {
		return err
	}
	if pool.hasMoved(ctx, harnessSessionID, setup.Cwd) {
		return errMovedAway
	}
	return agent.ResumeSession(ctx, agentSessionID, setup)
}

func (pool *Pool) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	agent, agentSessionID, err := pool.route(ctx, harnessSessionID)
	if err != nil {
		return err
	}
	return agent.Configure(ctx, agentSessionID, selection)
}

func (pool *Pool) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	agent, agentSessionID, err := pool.route(ctx, harnessSessionID)
	if err != nil {
		return "", err
	}
	stopReason, err := agent.Prompt(ctx, agentSessionID, prompt)
	if errors.Is(err, harness.ErrOutOfCredits) {
		where, _ := splitSessionID(harnessSessionID)
		pool.options.Accounts.Exhausted(ctx, where.accountID)
	}
	return stopReason, err
}

func (pool *Pool) CanSteer() bool {
	return true
}

func (pool *Pool) Steer(ctx context.Context, harnessSessionID string, text string) error {
	agent, agentSessionID, err := pool.route(ctx, harnessSessionID)
	if err != nil {
		return err
	}
	return agent.Steer(ctx, agentSessionID, text)
}

func (pool *Pool) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	agent, agentSessionID, err := pool.route(ctx, harnessSessionID)
	if err != nil {
		return nil
	}
	return agent.TakeBackSteers(ctx, agentSessionID)
}

func (pool *Pool) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	agent, agentSessionID, err := pool.route(ctx, harnessSessionID)
	if err != nil {
		return err
	}
	return agent.RunCommand(ctx, agentSessionID, command)
}

func (pool *Pool) Cancel(harnessSessionID string) error {
	where, agentSessionID := splitSessionID(harnessSessionID)
	agent := pool.existing(where)
	if agent == nil {
		return nil
	}
	return agent.Cancel(agentSessionID)
}

func (pool *Pool) Close(ctx context.Context) error {
	pool.mutex.Lock()
	agents := pool.agents
	pool.agents = map[place]*Kiro{}
	pool.mutex.Unlock()
	var closing sync.WaitGroup
	for _, agent := range agents {
		closing.Go(func() { agent.Close(ctx) })
	}
	closing.Wait()
	return nil
}

func (pool *Pool) Usage(ctx context.Context) (harness.Usage, error) {
	return pool.agentFor(harness.Credential{}).Usage(ctx)
}

func (pool *Pool) AccountUsage(ctx context.Context, credential harness.Credential) (harness.Usage, error) {
	return pool.agentFor(credential).Usage(ctx)
}

func (pool *Pool) CheckKey(ctx context.Context, key string) (string, error) {
	folder, err := os.MkdirTemp("", "miko-kiro-key-")
	if err != nil {
		return "", fmt.Errorf("make a folder for the key check: %w", err)
	}
	defer os.RemoveAll(folder)
	ctx, cancel := context.WithTimeout(ctx, checkKeyTimeout)
	defer cancel()
	checker := New(pool.agentOptions(key, folder))
	email, signedIn := checker.whoami(ctx)
	if !signedIn {
		return "", errors.New("Kiro did not accept this key")
	}
	return email, nil
}

func (pool *Pool) Forget(ctx context.Context, accountID string) {
	pool.mutex.Lock()
	forgotten := []*Kiro{}
	for where, agent := range pool.agents {
		if where.accountID == accountID {
			forgotten = append(forgotten, agent)
			delete(pool.agents, where)
		}
	}
	pool.mutex.Unlock()
	for _, agent := range forgotten {
		agent.Close(ctx)
	}
	if accountID != hostAccountID {
		os.RemoveAll(pool.dataFolder(accountID))
	}
}

func (pool *Pool) WatchIdle(ctx context.Context) {
	ticker := time.NewTicker(idleCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pool.stopIdle(ctx, time.Now().Add(-idleLimit))
		}
	}
}

func (pool *Pool) stopIdle(ctx context.Context, cutoff time.Time) {
	pool.mutex.Lock()
	agents := make([]*Kiro, 0, len(pool.agents))
	for _, agent := range pool.agents {
		agents = append(agents, agent)
	}
	pool.mutex.Unlock()
	for _, agent := range agents {
		agent.stopIfIdle(ctx, cutoff)
	}
}

func (pool *Pool) route(ctx context.Context, harnessSessionID string) (*Kiro, string, error) {
	where, agentSessionID := splitSessionID(harnessSessionID)
	credential, usable := pool.options.Accounts.Find(ctx, where.accountID)
	if !usable || (where.computerID != "" && pool.options.Cloud == nil) {
		return nil, "", errAccountUnavailable
	}
	return pool.agentAt(where, credential), agentSessionID, nil
}

func (pool *Pool) hasMoved(ctx context.Context, harnessSessionID string, folder string) bool {
	where, _ := splitSessionID(harnessSessionID)
	credential, _ := pool.options.Accounts.Find(ctx, where.accountID)
	now, _, err := pool.placeFor(ctx, credential, folder)
	return err != nil || now != where
}

func (pool *Pool) existing(where place) *Kiro {
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	return pool.agents[where]
}

func (pool *Pool) agentFor(credential harness.Credential) *Kiro {
	return pool.agentAt(place{accountID: credential.AccountID}, credential)
}

func (pool *Pool) agentAt(where place, credential harness.Credential) *Kiro {
	pool.mutex.Lock()
	defer pool.mutex.Unlock()
	if agent, found := pool.agents[where]; found {
		return agent
	}
	options := pool.accountOptions(credential)
	if where.computerID != "" {
		options = pool.remoteOptions(where, credential)
	}
	agent := New(options)
	pool.agents[where] = agent
	return agent
}

func (pool *Pool) remoteOptions(where place, credential harness.Credential) Options {
	options := pool.optionsNamed(where.String(), credential)
	options.StartRemote = pool.startIn(where, credential)
	options.ChatsFolder = filepath.Join(pool.dataFolder(credential.AccountID), "cloud-chats", where.computerID)
	options.CatalogFrom = func(ctx context.Context) harness.Catalog { return pool.agentFor(credential).Catalog(ctx) }
	return options
}

func (pool *Pool) accountOptions(credential harness.Credential) Options {
	if credential.AccountID == hostAccountID {
		return pool.options.Agent
	}
	return pool.optionsNamed(credential.AccountID, credential)
}

func (pool *Pool) optionsNamed(prefix string, credential harness.Credential) Options {
	folder := pool.dataFolder(credential.AccountID)
	os.MkdirAll(folder, 0o700)
	options := pool.agentOptions(credential.Key, folder)
	options.Listener = prefixedListener(prefix, pool.options.Agent.Listener)
	options.Machines = prefixedMachines(prefix, pool.options.Agent.Machines)
	options.Background = prefixedBackground(prefix, pool.options.Agent.Background)
	options.Shells = pool.options.Agent.Shells
	return options
}

func (pool *Pool) agentOptions(key string, dataFolder string) Options {
	options := pool.options.Agent
	options.Environment = append(append([]string{}, options.Environment...), "KIRO_API_KEY="+key, "XDG_DATA_HOME="+dataFolder)
	options.Listener = nil
	options.Machines = nil
	options.Background = nil
	options.Shells = nil
	return options
}

func (pool *Pool) dataFolder(accountID string) string {
	return filepath.Join(pool.options.DataRoot, accountID)
}

func prefixedListener(accountID string, listener harness.Listener) harness.Listener {
	if listener == nil {
		return nil
	}
	return func(event harness.Event) {
		event.HarnessSessionID = joinSessionID(accountID, event.HarnessSessionID)
		listener(event)
	}
}

func prefixedMachines(accountID string, machines harness.MachineFinder) harness.MachineFinder {
	if machines == nil {
		return nil
	}
	return func(ctx context.Context, agentSessionID string) (harness.Machine, error) {
		return machines(ctx, joinSessionID(accountID, agentSessionID))
	}
}

func prefixedBackground(accountID string, background harness.Backgrounder) harness.Backgrounder {
	if background == nil {
		return nil
	}
	return func(ctx context.Context, agentSessionID string, line string, process harness.MachineProcess) (string, error) {
		return background(ctx, joinSessionID(accountID, agentSessionID), line, process)
	}
}

func joinSessionID(accountID string, agentSessionID string) string {
	if accountID == hostAccountID || agentSessionID == "" {
		return agentSessionID
	}
	return accountID + sessionSeparator + agentSessionID
}

func splitSessionID(harnessSessionID string) (place, string) {
	prefix, agentSessionID, found := strings.Cut(harnessSessionID, sessionSeparator)
	if !found {
		return place{accountID: hostAccountID}, harnessSessionID
	}
	return parsePlace(prefix), agentSessionID
}
