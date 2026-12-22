package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/console"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
)

type appServer struct {
	process *acp.Process
	version string
}

func (server *appServer) alive() bool {
	select {
	case <-server.process.Exited():
		return false
	default:
		return true
	}
}

func (server *appServer) call(ctx context.Context, method string, params any, result any) error {
	if err := server.process.Connection.Call(ctx, method, params, result); err != nil {
		return fmt.Errorf("codex %s: %w", method, err)
	}
	return nil
}

func (server *appServer) stop(ctx context.Context) {
	server.process.Stop(ctx)
}

func (codex *Codex) runningServer(ctx context.Context) (*appServer, error) {
	codex.starting.Lock()
	defer codex.starting.Unlock()
	codex.touch()
	if codex.server != nil && codex.server.alive() {
		return codex.server, nil
	}
	server, err := codex.startServer(ctx)
	if err != nil {
		return nil, err
	}
	codex.mutex.Lock()
	codex.server = server
	codex.mutex.Unlock()
	return server, nil
}

func (codex *Codex) startServer(ctx context.Context) (*appServer, error) {
	command, found := codex.command()
	if !found {
		return nil, fmt.Errorf("codex is not installed; install it with %s", installCommandFor())
	}
	if err := hostcli.EnsureFolder(codex.options.Home); err != nil {
		return nil, err
	}
	catalogPath, err := codex.writeModelCatalog(ctx, command)
	if err != nil {
		return nil, err
	}
	if err := codex.checkBuiltInTools(ctx, command, catalogPath); err != nil {
		return nil, err
	}
	codex.rememberUserServers(codex.listUserServers(ctx, command))
	run := exec.Command(command, serverArguments(catalogPath)...)
	run.Dir = codex.options.Home
	run.Env = codex.environment()
	console.HideWindow(run)
	process, err := acp.StartCommand(run, codex, codex.options.Logs)
	if err != nil {
		return nil, fmt.Errorf("start codex: %w", err)
	}
	server := &appServer{process: process}
	if err := codex.initialize(ctx, server); err != nil {
		server.stop(ctx)
		return nil, err
	}
	return server, nil
}

func (codex *Codex) initialize(ctx context.Context, server *appServer) error {
	initCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	params := initializeParams{ClientInfo: clientInfo{Name: "miko", Version: "0.1.0"}, Capabilities: clientCapabilities{ExperimentalAPI: true}}
	var result initializeResult
	if err := server.call(initCtx, methodInitialize, params, &result); err != nil {
		return err
	}
	server.version = result.UserAgent
	return server.process.Connection.Notify(methodInitialized, nil)
}

func (codex *Codex) listUserServers(ctx context.Context, command string) []string {
	listCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	run := exec.CommandContext(listCtx, command, "mcp", "list", "--json")
	run.Env = codex.environment()
	console.HideWindow(run)
	output, err := run.Output()
	if err != nil {
		return nil
	}
	var entries []mcpListEntry
	if json.Unmarshal(output, &entries) != nil {
		return nil
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	return names
}

func (codex *Codex) rememberUserServers(names []string) {
	codex.mutex.Lock()
	defer codex.mutex.Unlock()
	codex.userServers = names
}

func (codex *Codex) command() (string, bool) {
	home, _ := os.UserHomeDir()
	return hostcli.Find(codex.options.Command, home, runtime.GOOS)
}

func (codex *Codex) environment() []string {
	return cliEnvironment(os.Environ(), codex.options.Environment)
}
