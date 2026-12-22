package machinetools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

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

func readTool() Tool {
	return Tool{
		Name:        Read,
		Description: readDescription,
		Parameters:  json.RawMessage(readParameters),
		Snippet:     "Read file contents",
		Guidelines:  []string{"Use read to examine files instead of cat or sed."},
		Kind:        "read",
		Run:         runRead,
	}
}

func runRead(ctx context.Context, place Place, raw json.RawMessage) Outcome {
	var arguments readArguments
	if problem := decodeArguments(Read, raw, &arguments, "path"); problem != "" {
		return Failed(problem)
	}
	content, err := place.Machine.ReadFile(ctx, place.Resolve(arguments.Path))
	if err != nil {
		return Failed(err.Error())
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

func readImage(mimeType string, content []byte) Outcome {
	header := fmt.Sprintf("Read image file [%s]", mimeType)
	fitted := FitImage(harness.Image{MimeType: mimeType, Data: content})
	if fitted.Note != "" {
		header += "\n" + fitted.Note
	}
	if !fitted.Fits {
		return Outcome{Text: header}
	}
	return Outcome{Text: header, Images: []harness.Image{fitted.Image}}
}

func readText(text string, displayPath string, offset int, limit int) Outcome {
	allLines := strings.Split(text, "\n")
	startLine := 0
	if offset > 0 {
		startLine = offset - 1
	}
	if startLine >= len(allLines) {
		return Failed(fmt.Sprintf("Offset %d is beyond end of file (%d lines total)", offset, len(allLines)))
	}
	selected := allLines[startLine:]
	limitedByUser := limit > 0 && limit < len(selected)
	if limitedByUser {
		selected = selected[:limit]
	}
	cut := truncateHead(strings.Join(selected, "\n"))
	firstLine := startLine + 1
	if cut.firstLineLarge {
		return Outcome{Text: fmt.Sprintf("[Line %d is %s, exceeds 50.0KB limit. Use bash: sed -n '%dp' %s | head -c %d]",
			firstLine, formatSize(len(selected[0])), firstLine, displayPath, maxOutputBytes)}
	}
	lastLine := startLine + cut.shownLines
	switch {
	case cut.truncated && cut.byBytes:
		return Outcome{Text: cut.content + fmt.Sprintf("\n\n[Showing lines %d-%d of %d (50.0KB limit). Use offset=%d to continue.]",
			firstLine, lastLine, len(allLines), lastLine+1)}
	case cut.truncated:
		return Outcome{Text: cut.content + fmt.Sprintf("\n\n[Showing lines %d-%d of %d. Use offset=%d to continue.]",
			firstLine, lastLine, len(allLines), lastLine+1)}
	case limitedByUser:
		remaining := len(allLines) - (startLine + limit)
		return Outcome{Text: cut.content + fmt.Sprintf("\n\n[%d more lines in file. Use offset=%d to continue.]",
			remaining, startLine+limit+1)}
	}
	return Outcome{Text: cut.content}
}
