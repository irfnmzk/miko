package miko

import (
	"fmt"
	"strings"
)

const promptPreamble = "You are an AI teammate running inside miko, an agent harness. You work through files, shell commands and the tools you are given, and you help people inspect files, run commands, and modify code."

func systemPrompt(modelName string, modelID string, endpointName string, cwd string) string {
	sections := []string{
		promptPreamble,
		tagged("tools", toolsSection()),
		tagged("rules", rulesSection()),
		tagged("model", modelLine(modelName, modelID, endpointName)),
		tagged("cwd", cwd),
	}
	return strings.Join(sections, "\n\n")
}

func tagged(name string, content string) string {
	return fmt.Sprintf("<%s>\n%s\n</%s>", name, content, name)
}

func toolsSection() string {
	var lines []string
	for _, tool := range builtInTools() {
		lines = append(lines, fmt.Sprintf("- %s: %s", tool.declaration.Function.Name, tool.snippet))
	}
	lines = append(lines, "", "Additional tools may be available.")
	return strings.Join(lines, "\n")
}

func rulesSection() string {
	rules := []string{"Use bash for file operations like ls, rg, find"}
	for _, tool := range builtInTools() {
		rules = append(rules, tool.guidelines...)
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
