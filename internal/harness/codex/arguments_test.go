package codex

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestCodexRunsWithoutTheUsersHooksSkillsProjectDocsOrShell(t *testing.T) {
	arguments := strings.Join(serverArguments("/miko/codex/model-catalog.json"), " ")

	for _, wanted := range []string{"--disable shell_tool", "--disable hooks", "--disable plugins", "project_doc_max_bytes=0", "skills.include_instructions=false", `model_catalog_json="/miko/codex/model-catalog.json"`} {
		if !strings.Contains(arguments, wanted) {
			t.Errorf("arguments miss %q: %s", wanted, arguments)
		}
	}
}

func TestTheModelCatalogLosesEveryBuiltInToolAndKeepsTheRest(t *testing.T) {
	patched, err := withoutBuiltInTools([]byte(`{"models":[{"slug":"m","apply_patch_tool_type":"freeform","tool_mode":"code_mode_only","multi_agent_version":"v2","experimental_supported_tools":["clock"],"supports_search_tool":true,"keep":"me"}]}`))
	if err != nil {
		t.Fatal(err)
	}

	var catalog struct {
		Models []map[string]any `json:"models"`
	}
	json.Unmarshal(patched, &catalog)
	model := catalog.Models[0]
	if model["apply_patch_tool_type"] != nil || model["tool_mode"] != nil || model["multi_agent_version"] != nil || model["supports_search_tool"] != false || model["keep"] != "me" {
		t.Errorf("model = %+v", model)
	}
	if tools, _ := model["experimental_supported_tools"].([]any); len(tools) != 0 {
		t.Errorf("tools = %v", tools)
	}
}

func TestAUserServerNamedLikeMikosIsNotTurnedOff(t *testing.T) {
	config := threadConfig([]harness.ToolServer{{Name: "computer", URL: "http://x"}}, []string{"computer", "notes"})

	if config["mcp_servers.notes.enabled"] != false || config["mcp_servers.computer.enabled"] != true {
		t.Errorf("config = %+v", config)
	}
}
