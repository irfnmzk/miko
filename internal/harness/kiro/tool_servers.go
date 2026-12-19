package kiro

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	defaultToolsWait    = 10 * time.Second
	toolServerPollEvery = 50 * time.Millisecond
)

var errToolsNotConnected = errors.New("kiro loaded the session without miko's tools")

func toolServerKey(server harness.ToolServer) string {
	parts := []string{server.Name, server.URL}
	for _, header := range server.Headers {
		parts = append(parts, header.Name+": "+header.Value)
	}
	return strings.Join(parts, "\n")
}

func (kiro *Kiro) visitsOf(servers []harness.ToolServer) []int {
	visits := make([]int, len(servers))
	if kiro.options.ToolServerVisits == nil {
		return visits
	}
	for index, server := range servers {
		visits[index] = kiro.options.ToolServerVisits(server)
	}
	return visits
}

func (kiro *Kiro) confirmToolServers(ctx context.Context, servers []harness.ToolServer, visitsBefore []int) error {
	if kiro.options.ToolServerVisits == nil {
		return nil
	}
	for index, server := range servers {
		if kiro.knowsToolServer(server) {
			continue
		}
		if !kiro.awaitVisit(ctx, server, visitsBefore[index]) {
			return fmt.Errorf("%w: %s", errToolsNotConnected, server.Name)
		}
	}
	kiro.rememberToolServers(servers)
	return nil
}

func (kiro *Kiro) awaitVisit(ctx context.Context, server harness.ToolServer, visitsBefore int) bool {
	deadline := time.Now().Add(kiro.toolsWait())
	for {
		if kiro.options.ToolServerVisits(server) > visitsBefore {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(toolServerPollEvery):
		}
	}
}

func (kiro *Kiro) toolsWait() time.Duration {
	if kiro.options.ToolsWait > 0 {
		return kiro.options.ToolsWait
	}
	return defaultToolsWait
}

func (kiro *Kiro) knowsToolServer(server harness.ToolServer) bool {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	return kiro.toolServers[toolServerKey(server)]
}

func (kiro *Kiro) rememberToolServers(servers []harness.ToolServer) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	for _, server := range servers {
		kiro.toolServers[toolServerKey(server)] = true
	}
}
