package claude

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	effortOptionID  = "reasoningEffort"
	toolTimeoutMs   = "2147483647"
	mcpConfigName   = "mcp.json"
	thinkingDisplay = "summarized"
)

type startPlan struct {
	sessionID   string
	resume      bool
	model       string
	effort      string
	cwd         string
	toolServers []harness.ToolServer
	configPath  string
}

func cliArguments(plan startPlan) []string {
	arguments := []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
		"--include-partial-messages",
		"--replay-user-messages",
		"--setting-sources", "",
		"--strict-mcp-config",
		"--mcp-config", plan.configPath,
		"--tools", strings.Join(builtInTools, ","),
		"--permission-mode", "dontAsk",
		"--allowedTools", strings.Join(allowedTools(plan.toolServers), ","),
		"--thinking-display", thinkingDisplay,
		"--append-system-prompt", computerPrompt(plan.cwd),
	}
	if plan.model != "" {
		arguments = append(arguments, "--model", plan.model)
	}
	if plan.effort != "" {
		arguments = append(arguments, "--effort", plan.effort)
	}
	if plan.resume {
		return append(arguments, "--resume", plan.sessionID)
	}
	return append(arguments, "--session-id", plan.sessionID)
}

func allowedTools(servers []harness.ToolServer) []string {
	allowed := append([]string{}, builtInTools...)
	for _, server := range servers {
		allowed = append(allowed, mcpPrefix+server.Name)
	}
	return allowed
}

func computerPrompt(cwd string) string {
	return fmt.Sprintf(`<miko_computer>
You are a bot in miko. Your files and commands live on your own computer, not on the machine that runs you. Use the computer tools (read, bash, edit, write) for every file and command; their paths are on your computer. Your working folder there is %s. The working directory, platform and shell named elsewhere in this prompt belong to the machine that runs you: never use them, and never assume a file exists there.
</miko_computer>`, cwd)
}

type mcpServerConfig struct {
	Type    string            `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

func writeMCPConfig(path string, servers []harness.ToolServer) error {
	config := map[string]map[string]mcpServerConfig{"mcpServers": {}}
	for _, server := range servers {
		headers := map[string]string{}
		for _, header := range server.Headers {
			headers[header.Name] = header.Value
		}
		config["mcpServers"][server.Name] = mcpServerConfig{Type: "http", URL: server.URL, Headers: headers}
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("encode claude tool servers: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create claude session folder: %w", err)
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return fmt.Errorf("write claude tool servers: %w", err)
	}
	return nil
}

var inheritedPrefixesToDrop = []string{"CLAUDECODE=", "CLAUDE_CODE_", "CLAUDE_AGENT_SDK", "CLAUDE_PID=", "CLAUDE_EFFORT=", "ELECTRON_RUN_AS_NODE=", "AI_AGENT="}

var inheritedToKeep = []string{"CLAUDE_CODE_USE_BEDROCK=", "CLAUDE_CODE_USE_VERTEX=", "CLAUDE_CODE_USE_FOUNDRY=", "CLAUDE_CODE_OAUTH_TOKEN=", "CLAUDE_CODE_GIT_BASH_PATH="}

func cliEnvironment(inherited []string, extra []string) []string {
	environment := []string{}
	for _, entry := range inherited {
		if dropped(entry) {
			continue
		}
		environment = append(environment, entry)
	}
	environment = append(environment,
		"CLAUDE_CODE_ENTRYPOINT=sdk-cli",
		"CLAUDE_CODE_DISABLE_AUTO_MEMORY=1",
		"MCP_CONNECTION_NONBLOCKING=0",
		"MCP_TOOL_TIMEOUT="+toolTimeoutMs,
	)
	return append(environment, extra...)
}

func dropped(entry string) bool {
	for _, kept := range inheritedToKeep {
		if strings.HasPrefix(entry, kept) {
			return false
		}
	}
	for _, prefix := range inheritedPrefixesToDrop {
		if strings.HasPrefix(entry, prefix) {
			return true
		}
	}
	return false
}
