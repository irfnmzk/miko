package thread

import (
	"path"
	"regexp"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

var pageLine = regexp.MustCompile(`(?m)^::miko-page\{file="([^"]+)"(?:\s+title="([^"]*)")?\}\s*$`)

type ShownPage struct {
	File  string
	Title string
}

func PagesIn(text string) []ShownPage {
	if !strings.Contains(text, "::miko-page{") {
		return nil
	}
	pages := []ShownPage{}
	for _, match := range pageLine.FindAllStringSubmatch(text, -1) {
		pages = append(pages, ShownPage{File: match[1], Title: match[2]})
	}
	return pages
}

func pagesOfFolder(items []api.Item, threadID string) []string {
	prefix := "threads/" + threadID + "/"
	seen := map[string]bool{}
	files := []string{}
	for _, item := range items {
		if item.Kind != api.ItemMessage || item.Role != "assistant" {
			continue
		}
		for _, page := range PagesIn(item.Text) {
			inside, found := insideFolder(page.File, prefix)
			if !found || seen[inside] {
				continue
			}
			seen[inside] = true
			files = append(files, inside)
		}
	}
	return files
}

func insideFolder(file string, prefix string) (string, bool) {
	cleaned := path.Clean(strings.TrimPrefix(file, "./"))
	if path.IsAbs(cleaned) || cleaned == "." || strings.HasPrefix(cleaned, "../") || cleaned == ".." {
		return "", false
	}
	if strings.HasPrefix(cleaned, "threads/") {
		inside, found := strings.CutPrefix(cleaned, prefix)
		return inside, found && inside != ""
	}
	return cleaned, true
}
