package antigravity

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	agentName      = "miko"
	geminiFolder   = "gemini"
	agentFileName  = "miko.md"
	modelConfigID  = "model"
	effortConfigID = "thought_level"
)

const agentFile = `---
name: miko
description: A miko bot that works on its own computer through the computer tools.
excludeDefaultComponents: true
inheritCustomizations: false
tools:
  - update_steps
---
You are a bot in miko. Do all your work with the tools you are given.
`

func processArguments(geminiDir string) []string {
	return []string{"acp", "--gemini-dir", geminiDir, "--disable-telemetry", "--agent", agentName}
}

func writeAgentFile(geminiDir string) error {
	folder := filepath.Join(geminiDir, "config", "agents")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("create antigravity agent folder: %w", err)
	}
	if err := os.WriteFile(filepath.Join(folder, agentFileName), []byte(agentFile), 0o600); err != nil {
		return fmt.Errorf("write antigravity agent: %w", err)
	}
	return nil
}

var inheritedPrefixesToDrop = []string{"GEMINI_", "GOOGLE_", "AGY_"}

func cliEnvironment(inherited []string, geminiDir string, extra []string) []string {
	environment := []string{}
	for _, entry := range inherited {
		if hasAnyPrefix(entry, inheritedPrefixesToDrop) {
			continue
		}
		environment = append(environment, entry)
	}
	environment = append(environment, "GEMINI_HOME="+geminiDir, "AGY_CLI_DISABLE_AUTO_UPDATE=true")
	return append(environment, extra...)
}

func hasAnyPrefix(text string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}

func mcpServers(servers []harness.ToolServer) []acp.MCPServer {
	converted := make([]acp.MCPServer, 0, len(servers))
	for _, server := range servers {
		headers := make([]acp.HTTPHeader, 0, len(server.Headers))
		for _, header := range server.Headers {
			headers = append(headers, acp.HTTPHeader{Name: header.Name, Value: header.Value})
		}
		converted = append(converted, acp.MCPServer{Type: "http", Name: server.Name, URL: server.URL, Headers: headers})
	}
	return converted
}

func sessionMeta(servers []harness.ToolServer, cwd string) map[string]any {
	names := make([]string, 0, len(servers))
	for _, server := range servers {
		names = append(names, server.Name)
	}
	return map[string]any{"antigravity": map[string]any{
		"eagerMcpServers": names,
		"systemPrompt":    map[string]any{"append": computerPrompt(cwd)},
	}}
}

func computerPrompt(cwd string) string {
	return fmt.Sprintf(`<miko_computer>
You are a bot in miko. Your files and commands live on your own computer, not on the machine that runs you. Use the computer tools (read, bash, edit, write) for every file and command; their paths are on your computer. Your working folder there is %s. You have no other shell or file tools, and the working directory named elsewhere belongs to the machine that runs you: never use it. When you need something from the user, ask with miko's ask_user tool.
</miko_computer>`, cwd)
}
