package codex

import (
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	effortOptionID   = "reasoningEffort"
	toolTimeoutSecs  = 2147483
	approvalNever    = "never"
	sandboxReadOnly  = "read-only"
	reasoningSummary = "auto"
	approveAll       = "approve"
)

var disabledFeatures = []string{
	"shell_tool",
	"unified_exec",
	"view_image",
	"sleep_tool",
	"multi_agent",
	"goals",
	"defer_async_user_messaging",
	"image_generation",
	"hooks",
	"apps",
	"plugins",
	"browser_use",
	"computer_use",
	"memories",
}

var configOverrides = []string{
	`web_search="disabled"`,
	"project_doc_max_bytes=0",
	"skills.include_instructions=false",
	"skills.bundled.enabled=false",
	"include_environment_context=false",
	"include_permissions_instructions=false",
	"project_root_markers=[]",
	"check_for_update_on_startup=false",
}

func serverArguments(catalogPath string) []string {
	return append([]string{"app-server"}, lockedDownFlags(catalogPath)...)
}

func lockedDownFlags(catalogPath string) []string {
	flags := []string{}
	for _, feature := range disabledFeatures {
		flags = append(flags, "--disable", feature)
	}
	for _, override := range configOverrides {
		flags = append(flags, "-c", override)
	}
	return append(flags, "-c", fmt.Sprintf("model_catalog_json=%q", catalogPath))
}

func threadConfig(servers []harness.ToolServer, userServers []string) map[string]any {
	config := map[string]any{}
	ours := map[string]bool{}
	for _, server := range servers {
		ours[server.Name] = true
	}
	for _, name := range userServers {
		if !ours[name] {
			config["mcp_servers."+name+".enabled"] = false
		}
	}
	for _, server := range servers {
		headers := map[string]string{}
		for _, header := range server.Headers {
			headers[header.Name] = header.Value
		}
		prefix := "mcp_servers." + server.Name + "."
		config[prefix+"url"] = server.URL
		config[prefix+"http_headers"] = headers
		config[prefix+"tool_timeout_sec"] = toolTimeoutSecs
		config[prefix+"default_tools_approval_mode"] = approveAll
		config[prefix+"enabled"] = true
	}
	return config
}

func computerPrompt(cwd string) string {
	return fmt.Sprintf(`<miko_computer>
You are a bot in miko. Your files and commands live on your own computer, not on the machine that runs you. Use the computer tools (read, bash, edit, write) for every file and command; their paths are on your computer. Your working folder there is %s. You have no other shell, patch or file tools, and the working directory named elsewhere belongs to the machine that runs you: never use it. When you need something from the user, ask with miko's ask_user tool.
</miko_computer>`, cwd)
}

var inheritedPrefixesToDrop = []string{"CODEX_THREAD_ID=", "CODEX_SANDBOX", "CODEX_CI=", "CODEX_MANAGED_BY"}

func cliEnvironment(inherited []string, extra []string) []string {
	environment := []string{}
	for _, entry := range inherited {
		if hasAnyPrefix(entry, inheritedPrefixesToDrop) {
			continue
		}
		environment = append(environment, entry)
	}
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
