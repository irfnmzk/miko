package miko

import (
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const promptPreamble = "You are an AI teammate running inside miko, an agent harness. You work through files, shell commands and the tools you are given, and you help people inspect files, run commands, and modify code."

func systemPrompt(modelName string, modelID string, endpointName string, cwd string) string {
	sections := []string{
		promptPreamble,
		tagged("tools", toolsSection()),
		tagged("rules", rulesSection()),
		tagged("web", webSection),
		tagged("model", modelLine(modelName, modelID, endpointName)),
		tagged("cwd", cwd),
	}
	return strings.Join(sections, "\n\n")
}

const webSection = `You have no built-in web search.
- To read a page whose address you know, fetch it with bash (curl -sL <url>) and read only the part you need, or open it in your browser.
- To search the web, use a search tool from your connections: look for one with find_tools first.
- If none is connected, ask the user which search service they want, offering a short choice such as Exa, Tavily, Brave Search or Perplexity. When they pick one, find its official MCP server URL in the vendor's own docs and propose the connection with propose_connection, then end your turn.
- Do not search through your browser unless the user asks for that.`

func tagged(name string, content string) string {
	return fmt.Sprintf("<%s>\n%s\n</%s>", name, content, name)
}

func toolsSection() string {
	var lines []string
	for _, tool := range machinetools.All() {
		lines = append(lines, fmt.Sprintf("- %s: %s", tool.Name, tool.Snippet))
	}
	lines = append(lines, "", "Additional tools may be available.")
	return strings.Join(lines, "\n")
}

func rulesSection() string {
	rules := []string{"Use bash for file operations like ls, rg, find"}
	for _, tool := range machinetools.All() {
		rules = append(rules, tool.Guidelines...)
	}
	rules = append(rules, "Be concise in your responses", "Show file paths clearly when working with files")
	lines := make([]string, 0, len(rules))
	for _, rule := range rules {
		lines = append(lines, "- "+rule)
	}
	return strings.Join(lines, "\n")
}

func modelLine(modelName string, modelID string, endpointName string) string {
	if modelName == "" || modelName == modelID {
		return fmt.Sprintf("You are powered by the model %s (provider: %s).", modelID, endpointName)
	}
	return fmt.Sprintf("You are powered by the model %s (id: %s, provider: %s).", modelName, modelID, endpointName)
}
