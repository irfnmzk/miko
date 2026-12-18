package bot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	skillsFolder         = "skills"
	skillFileName        = "SKILL.md"
	maxSkillBytes        = 20 << 10
	maxListedSkills      = 100
	skillDescriptionCut  = 120
	skillHeaderLines     = 40
	skillRecordSeparator = "\x1e"
)

var skillNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

type skillEntry struct {
	folder      string
	name        string
	description string
	problem     string
}

func parseSkill(folder string, size int, header string) skillEntry {
	entry := skillEntry{folder: folder}
	fields, found := frontmatter(header)
	switch {
	case !found:
		entry.problem = "no header; start the file with --- name: … description: … ---"
	case !skillNamePattern.MatchString(fields["name"]):
		entry.problem = "the name must be lowercase letters, digits, dots or dashes"
	case fields["description"] == "":
		entry.problem = "the header has no description"
	case size > maxSkillBytes:
		entry.problem = fmt.Sprintf("it is %d bytes; keep a skill under %d and move details to files beside it", size, maxSkillBytes)
	}
	entry.name = fields["name"]
	entry.description = fields["description"]
	return entry
}

func frontmatter(text string) (map[string]string, bool) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil, false
	}
	fields := map[string]string{}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			return fields, true
		}
		key, value, isField := strings.Cut(line, ":")
		if isField && !strings.HasPrefix(line, " ") {
			fields[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return nil, false
}

func skillsIndex(entries []skillEntry) string {
	var builder strings.Builder
	builder.WriteString("\nYour skills (skills/<name>/SKILL.md; when one matches or partly matches the task, read it with cat before you start):\n")
	if len(entries) == 0 {
		builder.WriteString("(none yet)\n")
		return builder.String()
	}
	for index, entry := range entries {
		if index == maxListedSkills {
			fmt.Fprintf(&builder, "(%d more; list them with ls skills)\n", len(entries)-maxListedSkills)
			break
		}
		if entry.problem != "" {
			fmt.Fprintf(&builder, "- %s: BROKEN, fix it: %s\n", entry.folder, entry.problem)
			continue
		}
		fmt.Fprintf(&builder, "- %s: %s\n", entry.name, shorten(entry.description, skillDescriptionCut))
	}
	return builder.String()
}

const windowsSkillsTemplate = `Get-ChildItem -LiteralPath %s -Directory -ErrorAction SilentlyContinue | ForEach-Object { $file = Join-Path $_.FullName '%s'; if (Test-Path -LiteralPath $file -PathType Leaf) { Write-Output ('%s%s/' + $_.Name + '/%s%s' + (Get-Item -LiteralPath $file).Length); Get-Content -LiteralPath $file -TotalCount %d -Encoding UTF8; Write-Output '' } }`

func (service *Service) skills(ctx context.Context, botID string) []skillEntry {
	if service.options.Machine == nil {
		return hostSkills(filepath.Join(service.homeOf(botID), skillsFolder))
	}
	line := fmt.Sprintf(`for f in %s/*/%s; do [ -f "$f" ] || continue; printf '%s%%s%s%%s\n' "$f" "$(wc -c < "$f")"; head -n %d "$f"; echo; done`,
		skillsFolder, skillFileName, skillRecordSeparator, skillRecordSeparator, skillHeaderLines)
	windowsLine := fmt.Sprintf(windowsSkillsTemplate, skillsFolder, skillFileName, skillRecordSeparator, skillsFolder, skillFileName, skillRecordSeparator, skillHeaderLines)
	output, err := service.runInHome(ctx, botID, line, windowsLine)
	if err != nil {
		return nil
	}
	return parseSkillListing(output)
}

func parseSkillListing(output string) []skillEntry {
	entries := []skillEntry{}
	for _, record := range strings.Split(output, skillRecordSeparator+skillsFolder+"/")[1:] {
		location, rest, _ := strings.Cut(record, skillRecordSeparator)
		sizeText, header, _ := strings.Cut(rest, "\n")
		size, _ := strconv.Atoi(strings.TrimSpace(sizeText))
		entries = append(entries, parseSkill(strings.TrimSuffix(location, "/"+skillFileName), size, header))
	}
	sortSkills(entries)
	return entries
}

func hostSkills(root string) []skillEntry {
	folders, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	entries := []skillEntry{}
	for _, folder := range folders {
		content, err := os.ReadFile(filepath.Join(root, folder.Name(), skillFileName))
		if err != nil {
			continue
		}
		entries = append(entries, parseSkill(folder.Name(), len(content), string(content)))
	}
	sortSkills(entries)
	return entries
}

func sortSkills(entries []skillEntry) {
	sort.Slice(entries, func(left, right int) bool { return entries[left].folder < entries[right].folder })
}
