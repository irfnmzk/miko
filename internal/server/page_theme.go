package server

import (
	"bytes"
	"path"
	"regexp"
	"strings"
)

const themedPageLimit = 8 << 20

const pageFontSans = `-apple-system, BlinkMacSystemFont, "Inter Variable", "Segoe UI", system-ui, sans-serif`
const pageFontMono = `ui-monospace, "SF Mono", "SFMono-Regular", Menlo, Consolas, "Liberation Mono", monospace`

var pageThemes = map[string][][2]string{
	"light": {
		{"color-scheme", "light"},
		{"--background", "oklch(99.2% 0 0)"},
		{"--foreground", "oklch(21% 0.006 285.885)"},
		{"--card", "#fff"},
		{"--muted", "oklch(98.5% 0 0)"},
		{"--muted-foreground", "oklch(55.2% 0.016 285.938)"},
		{"--border", "oklch(92% 0.004 286.32)"},
		{"--primary", "oklch(0.488 0.217 264)"},
	},
	"dark": {
		{"color-scheme", "dark"},
		{"--background", "#000"},
		{"--foreground", "oklch(97% 0 0)"},
		{"--card", "color-mix(in srgb, oklch(14.5% 0 0) 97%, #fff)"},
		{"--muted", "rgb(255 255 255 / 3%)"},
		{"--muted-foreground", "oklch(70.8% 0 0)"},
		{"--border", "rgb(255 255 255 / 8%)"},
		{"--primary", "oklch(0.571 0.21 264)"},
	},
}

var pageSharedTokens = [][2]string{
	{"--radius", "0.5rem"},
	{"--font-sans", pageFontSans},
	{"--font-mono", pageFontMono},
	{"--chart-1", "oklch(62.3% 0.214 259.815)"},
	{"--chart-2", "oklch(69.6% 0.17 162.48)"},
	{"--chart-3", "oklch(76.9% 0.188 70.08)"},
	{"--chart-4", "oklch(66.7% 0.295 322.15)"},
	{"--chart-5", "oklch(63.7% 0.237 25.331)"},
}

var headTag = regexp.MustCompile(`(?i)<head(?:\s[^>]*)?>`)
var htmlTag = regexp.MustCompile(`(?i)<html(?:\s[^>]*)?>`)

func pageThemeStyle(theme string) (string, bool) {
	tokens, found := pageThemes[theme]
	if !found {
		return "", false
	}
	var builder strings.Builder
	builder.WriteString(`<style data-miko-theme>:root{`)
	for _, token := range append(append([][2]string{}, tokens...), pageSharedTokens...) {
		builder.WriteString(token[0] + ":" + token[1] + ";")
	}
	builder.WriteString("}</style>")
	return builder.String(), true
}

func isPageDocument(name string) bool {
	extension := strings.ToLower(path.Ext(name))
	return extension == ".html" || extension == ".htm"
}

func injectPageTheme(document []byte, style string) []byte {
	for _, tag := range []*regexp.Regexp{headTag, htmlTag} {
		if location := tag.FindIndex(document); location != nil {
			return splice(document, location[1], style)
		}
	}
	if doctype := bytes.Index(bytes.ToLower(document), []byte("<!doctype")); doctype >= 0 {
		if end := bytes.IndexByte(document[doctype:], '>'); end >= 0 {
			return splice(document, doctype+end+1, style)
		}
	}
	return splice(document, 0, style)
}

func splice(document []byte, at int, insert string) []byte {
	result := make([]byte, 0, len(document)+len(insert))
	result = append(result, document[:at]...)
	result = append(result, insert...)
	return append(result, document[at:]...)
}
