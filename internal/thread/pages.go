package thread

import (
	"regexp"
	"strings"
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
