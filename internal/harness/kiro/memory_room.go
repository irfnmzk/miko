package kiro

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMemoryRoot   = "/sys/fs/cgroup"
	roomForOneKiro      = 800 << 20
	quietBeforeStopping = 30 * time.Second
)

type memoryUse struct {
	limit int64
	used  int64
}

func (use memoryUse) roomLeft() int64 {
	return use.limit - use.used
}

func readMemoryUse(root string) (memoryUse, bool) {
	limit, limited := readMemoryNumber(filepath.Join(root, "memory.max"))
	if !limited {
		return memoryUse{}, false
	}
	current, found := readMemoryNumber(filepath.Join(root, "memory.current"))
	if !found {
		return memoryUse{}, false
	}
	reclaimable := readStatValue(filepath.Join(root, "memory.stat"), "inactive_file")
	return memoryUse{limit: limit, used: current - reclaimable}, true
}

func readMemoryNumber(path string) (int64, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	number, err := strconv.ParseInt(strings.TrimSpace(string(content)), 10, 64)
	return number, err == nil
}

func readStatValue(path string, name string) int64 {
	file, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, found := strings.Cut(scanner.Text(), " ")
		if !found || key != name {
			continue
		}
		number, _ := strconv.ParseInt(value, 10, 64)
		return number
	}
	return 0
}

func (pool *Pool) makeRoom(ctx context.Context) {
	for _, agent := range pool.quietAgentsOldestFirst() {
		use, known := readMemoryUse(pool.options.MemoryRoot)
		if !known || use.roomLeft() >= roomForOneKiro {
			return
		}
		agent.stopIfIdleNow(ctx, time.Now().Add(-quietBeforeStopping))
	}
}

func (pool *Pool) quietAgentsOldestFirst() []*Kiro {
	pool.mutex.Lock()
	agents := make([]*Kiro, 0, len(pool.agents))
	for _, agent := range pool.agents {
		if agent.isRemote() {
			continue
		}
		agents = append(agents, agent)
	}
	pool.mutex.Unlock()
	sort.Slice(agents, func(first, second int) bool {
		return agents[first].activity.lastUse().Before(agents[second].activity.lastUse())
	})
	return agents
}
