package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type Listener func(Info, bool)

type Manager struct {
	mutex     sync.Mutex
	shell     []string
	listener  Listener
	terminals map[string]*Terminal
}

func NewManager(listener Listener) *Manager {
	return &Manager{shell: defaultShell(), listener: listener, terminals: map[string]*Terminal{}}
}

func (manager *Manager) Open(sessionID string, cwd string, columns int, rows int) (Info, error) {
	if columns <= 0 || rows <= 0 {
		columns, rows = 80, 24
	}
	terminal, err := start(newID(), sessionID, cwd, manager.shell, columns, rows)
	if err != nil {
		return Info{}, err
	}
	manager.mutex.Lock()
	manager.terminals[terminal.info.ID] = terminal
	manager.mutex.Unlock()
	go func() {
		<-terminal.Exited()
		manager.notify(terminal.Info(), false)
	}()
	info := terminal.Info()
	manager.notify(info, false)
	return info, nil
}

func (manager *Manager) Get(id string) (*Terminal, error) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	terminal, found := manager.terminals[id]
	if !found {
		return nil, ErrNotFound
	}
	return terminal, nil
}

func (manager *Manager) List(sessionID string) []Info {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	infos := []Info{}
	for _, terminal := range manager.terminals {
		if info := terminal.Info(); info.SessionID == sessionID {
			infos = append(infos, info)
		}
	}
	sort.Slice(infos, func(left, right int) bool { return infos[left].CreatedAt.Before(infos[right].CreatedAt) })
	return infos
}

func (manager *Manager) Close(id string) error {
	manager.mutex.Lock()
	terminal, found := manager.terminals[id]
	delete(manager.terminals, id)
	manager.mutex.Unlock()
	if !found {
		return ErrNotFound
	}
	terminal.stop()
	manager.notify(terminal.Info(), true)
	return nil
}

func (manager *Manager) CloseSession(sessionID string) {
	for _, info := range manager.List(sessionID) {
		manager.Close(info.ID)
	}
}

func (manager *Manager) CloseAll() {
	manager.mutex.Lock()
	ids := make([]string, 0, len(manager.terminals))
	for id := range manager.terminals {
		ids = append(ids, id)
	}
	manager.mutex.Unlock()
	var group sync.WaitGroup
	for _, id := range ids {
		group.Add(1)
		go func() {
			defer group.Done()
			manager.Close(id)
		}()
	}
	group.Wait()
}

func (manager *Manager) notify(info Info, removed bool) {
	if manager.listener != nil {
		manager.listener(info, removed)
	}
}

func defaultShell() []string {
	if runtime.GOOS == "windows" {
		if comspec := os.Getenv("COMSPEC"); comspec != "" {
			return []string{comspec}
		}
		return []string{"powershell.exe"}
	}
	if shell := os.Getenv("SHELL"); shell != "" {
		return []string{shell}
	}
	return []string{"/bin/sh"}
}

func shellName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".exe")
}

func newID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
