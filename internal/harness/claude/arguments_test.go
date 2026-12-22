package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestClaudeStartedFromAnotherClaudeDoesNotJoinItsSession(t *testing.T) {
	inherited := []string{"PATH=/usr/bin", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=abc", "CLAUDE_CODE_OAUTH_TOKEN=keep", "CLAUDE_EFFORT=high", "CLAUDE_CONFIG_DIR=/x"}

	environment := cliEnvironment(inherited, nil)

	for _, dropped := range []string{"CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=abc", "CLAUDE_EFFORT=high"} {
		if slices.Contains(environment, dropped) {
			t.Errorf("%s was passed on", dropped)
		}
	}
	for _, kept := range []string{"PATH=/usr/bin", "CLAUDE_CODE_OAUTH_TOKEN=keep", "CLAUDE_CONFIG_DIR=/x", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1"} {
		if !slices.Contains(environment, kept) {
			t.Errorf("%s is missing", kept)
		}
	}
}

func TestClaudeGetsOnlyMikosToolsAndNoneOfTheUsersSettings(t *testing.T) {
	servers := []harness.ToolServer{{Name: "miko"}, {Name: "computer"}}

	arguments := strings.Join(cliArguments(startPlan{sessionID: "s1", toolServers: servers, configPath: "/c/mcp.json", model: "opus", effort: "high"}), " ")

	for _, wanted := range []string{"--setting-sources  --strict-mcp-config", "--tools WebSearch,WebFetch,TodoWrite", "--allowedTools WebSearch,WebFetch,TodoWrite,mcp__miko,mcp__computer", "--permission-mode dontAsk", "--model opus", "--effort high", "--session-id s1"} {
		if !strings.Contains(arguments, wanted) {
			t.Errorf("missing %q in %s", wanted, arguments)
		}
	}
}

func TestToolServerTokensGoInAPrivateFileNotOnTheCommandLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s1", "mcp.json")
	servers := []harness.ToolServer{{Name: "miko", URL: "http://127.0.0.1:1/mcp", Headers: []harness.Header{{Name: "Authorization", Value: "Bearer secret"}}}}

	if err := writeMCPConfig(path, servers); err != nil {
		t.Fatalf("write: %v", err)
	}

	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", info.Mode().Perm())
	}
	var config map[string]map[string]mcpServerConfig
	data, _ := os.ReadFile(path)
	json.Unmarshal(data, &config)
	if config["mcpServers"]["miko"].Headers["Authorization"] != "Bearer secret" {
		t.Errorf("config = %s", data)
	}
	if strings.Contains(strings.Join(cliArguments(startPlan{toolServers: servers, configPath: path}), " "), "secret") {
		t.Error("the token is on the command line")
	}
}
