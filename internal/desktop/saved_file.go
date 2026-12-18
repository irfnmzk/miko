package desktop

import (
	"log"
	"slices"
	"sync"
)

type savedFile struct {
	home  string
	mutex sync.Mutex
}

func (file *savedFile) read() (savedSettings, error) {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	return readSettings(file.home)
}

func (file *savedFile) update(change func(saved *savedSettings)) error {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	saved, err := readSettings(file.home)
	if err != nil {
		return err
	}
	before := saved
	before.Servers = slices.Clone(saved.Servers)
	change(&saved)
	logPlaceChange(before, saved)
	return writeSettings(file.home, saved)
}

func logPlaceChange(before savedSettings, after savedSettings) {
	if before.Mode == after.Mode && before.Server == after.Server && slices.Equal(before.Servers, after.Servers) {
		return
	}
	log.Printf("workspaces: mode %q → %q, server %q → %q, saved %v → %v", before.Mode, after.Mode, before.Server, after.Server, before.Servers, after.Servers)
}
