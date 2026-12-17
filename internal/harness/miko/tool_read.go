package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const maxImageBytes = 3 * 1024 * 1024

const readDescription = "Read the contents of a file. Supports text files and images (jpg, png, gif, webp). Images are sent as attachments. For text files, output is truncated to 2000 lines or 50KB (whichever is hit first). Use offset/limit for large files. When you need the full file, continue with offset until complete."

const readParameters = `{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "Path to the file to read (relative or absolute)"},
    "offset": {"type": "number", "description": "Line number to start reading from (1-indexed)"},
    "limit": {"type": "number", "description": "Maximum number of lines to read"}
  },
  "required": ["path"]
}`

type readArguments struct {
	Path   string   `json:"path"`
	Offset flexible `json:"offset"`
	Limit  flexible `json:"limit"`
}

func readTool() builtInTool {
	return builtInTool{
		declaration: declare(toolRead, readDescription, readParameters),
		snippet:     "Read file contents",
		guidelines:  []string{"Use read to examine files instead of cat or sed."},
		kind:        "read",
		run:         runRead,
	}
}

func runRead(ctx context.Context, place workspace, raw json.RawMessage) toolOutcome {
	var arguments readArguments
	if problem := decodeArguments(toolRead, raw, &arguments, "path"); problem != "" {
		return failedOutcome(problem)
	}
	content, err := place.machine.ReadFile(ctx, place.resolve(arguments.Path))
	if err != nil {
		return failedOutcome(err.Error())
	}
	if mimeType, isImage := imageType(content); isImage {
		return readImage(mimeType, content)
	}
	return readText(string(content), arguments.Path, int(arguments.Offset), int(arguments.Limit))
}

func imageType(content []byte) (string, bool) {
	mimeType := http.DetectContentType(content)
	switch mimeType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return mimeType, true
	}
	return "", false
}

func readImage(mimeType string, content []byte) toolOutcome {
	header := fmt.Sprintf("Read image file [%s]", mimeType)
	if len(content) > maxImageBytes {
		return toolOutcome{text: header + "\n[Image omitted: could not be resized below the inline image size limit.]"}
	}
	return toolOutcome{text: header, images: []harness.Image{{MimeType: mimeType, Data: content}}}
}

func readText(text string, displayPath string, offset int, limit int) toolOutcome {
	allLines := strings.Split(text, "\n")
	startLine := 0
	if offset > 0 {
		startLine = offset - 1
	}
	if startLine >= len(allLines) {
		return failedOutcome(fmt.Sprintf("Offset %d is beyond end of file (%d lines total)", offset, len(allLines)))
	}
	selected := allLines[startLine:]
	limitedByUser := limit > 0 && limit < len(selected)
	if limitedByUser {
		selected = selected[:limit]
	}
	cut := truncateHead(strings.Join(selected, "\n"))
	firstLine := startLine + 1
	if cut.firstLineLarge {
		return toolOutcome{text: fmt.Sprintf("[Line %d is %s, exceeds 50.0KB limit. Use bash: sed -n '%dp' %s | head -c %d]",
			firstLine, formatSize(len(selected[0])), firstLine, displayPath, maxOutputBytes)}
	}
	lastLine := startLine + cut.shownLines
	switch {
	case cut.truncated && cut.byBytes:
		return toolOutcome{text: cut.content + fmt.Sprintf("\n\n[Showing lines %d-%d of %d (50.0KB limit). Use offset=%d to continue.]",
			firstLine, lastLine, len(allLines), lastLine+1)}
	case cut.truncated:
		return toolOutcome{text: cut.content + fmt.Sprintf("\n\n[Showing lines %d-%d of %d. Use offset=%d to continue.]",
			firstLine, lastLine, len(allLines), lastLine+1)}
	case limitedByUser:
		remaining := len(allLines) - (startLine + limit)
		return toolOutcome{text: cut.content + fmt.Sprintf("\n\n[%d more lines in file. Use offset=%d to continue.]",
			remaining, startLine+limit+1)}
	}
	return toolOutcome{text: cut.content}
}
