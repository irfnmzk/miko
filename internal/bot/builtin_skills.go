package bot

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
)

//go:embed builtin_skills/*.md builtin_skills_pc/*.md
var builtinSkillFiles embed.FS

var readMikoSkillSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The built-in skill's name, as your skills list shows it, like miko-browser."}
  },
  "required": ["name"]
}`)

func readMikoSkillTool() mcp.Tool {
	return mcp.Tool{Name: "read_miko_skill", Description: "Read one of miko's built-in skills: how to use your browser, pages, computer, outside services, routines and watchers, and how to write skills.", InputSchema: readMikoSkillSchema}
}

func builtinSkills() []skillEntry {
	files, err := builtinSkillFiles.ReadDir("builtin_skills")
	if err != nil {
		return nil
	}
	entries := []skillEntry{}
	for _, file := range files {
		content, err := builtinSkillFiles.ReadFile(path.Join("builtin_skills", file.Name()))
		if err != nil {
			continue
		}
		entries = append(entries, parseSkill(strings.TrimSuffix(file.Name(), ".md"), len(content), string(content)))
	}
	sort.Slice(entries, func(left, right int) bool { return entries[left].name < entries[right].name })
	return entries
}

func builtinSkillsIndex() string {
	var builder strings.Builder
	builder.WriteString("\nmiko's built-in skills (read one with read_miko_skill before that kind of work):\n")
	for _, entry := range builtinSkills() {
		fmt.Fprintf(&builder, "- %s: %s\n", entry.name, entry.description)
	}
	return builder.String()
}

func readMikoSkill(name string, onPC bool) (string, error) {
	name = strings.TrimSpace(name)
	for _, entry := range builtinSkills() {
		if entry.name != name {
			continue
		}
		if onPC {
			if content, err := builtinSkillFiles.ReadFile(path.Join("builtin_skills_pc", entry.folder+".md")); err == nil {
				return string(content), nil
			}
		}
		content, err := builtinSkillFiles.ReadFile(path.Join("builtin_skills", entry.folder+".md"))
		if err != nil {
			return "", err
		}
		return string(content), nil
	}
	return "", errors.New("no built-in skill " + name + "; your skills list shows their names")
}
