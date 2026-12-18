package desktop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/computer"
)

const pcAgentsFolder = "pc-agents"

type startAgent func(ctx context.Context, settings agent.Settings) error

type runningAgent struct {
	stop context.CancelFunc
}

type pcAgents struct {
	folder  string
	start   startAgent
	changed func()
	mutex   sync.Mutex
	running map[string]*runningAgent
}

func newPCAgents(home string, start startAgent) *pcAgents {
	return &pcAgents{folder: filepath.Join(home, pcAgentsFolder), start: start, changed: func() {}, running: map[string]*runningAgent{}}
}

func (agents *pcAgents) servers() []string {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()
	servers := make([]string, 0, len(agents.running))
	for server := range agents.running {
		servers = append(servers, server)
	}
	slices.Sort(servers)
	return servers
}

func (agents *pcAgents) stateFolder(server string) string {
	digest := sha256.Sum256([]byte(server))
	return filepath.Join(agents.folder, hex.EncodeToString(digest[:6]))
}

func (agents *pcAgents) register(server string, joinToken string) {
	state := agent.State{Folder: agents.stateFolder(server)}
	if err := state.ForgetLink(); err != nil {
		log.Printf("forget the old link to %s: %v", server, err)
	}
	agents.run(server, joinToken)
}

func (agents *pcAgents) resumeAll() {
	entries, err := os.ReadDir(agents.folder)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		link, found, err := agent.State{Folder: filepath.Join(agents.folder, entry.Name())}.ReadLink()
		if err != nil || !found {
			continue
		}
		agents.run(link.Server, "")
	}
}

func (agents *pcAgents) run(server string, joinToken string) {
	agents.mutex.Lock()
	if previous, found := agents.running[server]; found {
		previous.stop()
	}
	ctx, stop := context.WithCancel(context.Background())
	current := &runningAgent{stop: stop}
	agents.running[server] = current
	agents.mutex.Unlock()
	agents.changed()
	settings := agent.Settings{Server: server, JoinToken: joinToken, StateFolder: agents.stateFolder(server), Image: pcImage()}
	go func() {
		if err := agents.start(ctx, settings); err != nil && ctx.Err() == nil {
			log.Printf("this pc stopped serving %s: %v", server, err)
		}
		agents.finished(server, current)
	}()
}

func pcImage() string {
	if shell := computer.LocalShell(); shell != "" {
		return "pc-" + runtime.GOOS + "-" + shell
	}
	return "pc-" + runtime.GOOS
}

func (agents *pcAgents) finished(server string, ended *runningAgent) {
	agents.mutex.Lock()
	current := agents.running[server] == ended
	if current {
		delete(agents.running, server)
	}
	agents.mutex.Unlock()
	if current {
		agents.changed()
	}
}

func (agents *pcAgents) stopAll() {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()
	for server, running := range agents.running {
		running.stop()
		delete(agents.running, server)
	}
}
