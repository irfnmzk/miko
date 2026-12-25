package machinetools

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const maxBashTimeout = 30 * time.Minute

const bashDescription = "Execute a bash command in the current working directory. Returns stdout and stderr. Output is truncated to last 2000 lines or 50KB (whichever is hit first). Optionally provide a timeout in seconds. For servers and commands that take more than a minute, use run_in_background instead of nohup or &."

const bashParameters = `{
  "type": "object",
  "properties": {
    "command": {"type": "string", "description": "Shell command to execute"},
    "timeout": {"type": "number", "description": "Timeout in seconds, at most 1800 (optional)"}
  },
  "required": ["command"]
}`

type bashArguments struct {
	Command string   `json:"command"`
	Timeout flexible `json:"timeout"`
}

type bashEnding int

const (
	bashExited bashEnding = iota
	bashAborted
	bashTimedOut
	bashMoved
	bashMovedWhenSlow
)

func bashTool() Tool {
	return Tool{
		Name:        Bash,
		Description: bashDescription,
		Parameters:  json.RawMessage(bashParameters),
		Snippet:     "Execute bash commands (ls, grep, find, etc.)",
		Kind:        "execute",
		Run:         runBash,
	}
}

func runBash(ctx context.Context, place Place, raw json.RawMessage) Outcome {
	var arguments bashArguments
	if problem := decodeArguments(Bash, raw, &arguments, "command"); problem != "" {
		return Failed(problem)
	}
	timeout, problem := bashTimeout(float64(arguments.Timeout))
	if problem != "" {
		return Failed(problem)
	}
	process, err := place.Machine.Start(ctx, harness.MachineCommand{Line: arguments.Command, Directory: place.Cwd, Timeout: harness.BackgroundLimit})
	if err != nil {
		return Failed(err.Error())
	}
	ending, jobID := waitForBash(ctx, place, arguments.Command, process, timeout)
	output := formatBashOutput(string(process.Output()))
	switch ending {
	case bashMoved, bashMovedWhenSlow:
		return Outcome{Text: appendStatus(output, harness.MovedNote(jobID, ending == bashMoved))}
	case bashAborted:
		return Failed(appendStatus(output, "Command aborted"))
	case bashTimedOut:
		return Failed(appendStatus(output, fmt.Sprintf("Command timed out after %g seconds", float64(arguments.Timeout))))
	}
	if code := process.ExitCode(); code != 0 {
		return Failed(appendStatus(output, fmt.Sprintf("Command exited with code %d", code)))
	}
	if output == "" {
		output = "(no output)"
	}
	return Outcome{Text: output}
}

func bashTimeout(seconds float64) (time.Duration, string) {
	if seconds == 0 {
		return maxBashTimeout, ""
	}
	if seconds < 0 || math.IsInf(seconds, 0) || math.IsNaN(seconds) {
		return 0, "Invalid timeout: must be a finite number of seconds"
	}
	timeout := time.Duration(seconds * float64(time.Second))
	if timeout > maxBashTimeout {
		return 0, fmt.Sprintf("Invalid timeout: maximum is %g seconds", maxBashTimeout.Seconds())
	}
	return timeout, ""
}

func waitForBash(ctx context.Context, place Place, line string, process harness.MachineProcess, timeout time.Duration) (bashEnding, string) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	steered := place.steeredSignal()
	slow := place.slowSignal()
	for {
		select {
		case <-process.Done():
			return bashExited, ""
		case <-ctx.Done():
			process.Kill()
			<-process.Done()
			return bashAborted, ""
		case <-timer.C:
			process.Kill()
			<-process.Done()
			return bashTimedOut, ""
		case <-steered:
			jobID, err := place.Background(line, process)
			if err == nil {
				return bashMoved, jobID
			}
			steered = nil
		case <-slow:
			jobID, err := place.Background(line, process)
			if err == nil {
				return bashMovedWhenSlow, jobID
			}
			slow = nil
		}
	}
}

func formatBashOutput(output string) string {
	cut := truncateTail(output)
	if !cut.truncated {
		return cut.content
	}
	startLine := cut.totalLines - cut.shownLines + 1
	switch {
	case cut.lastLinePartial:
		lastLine := splitLines(output)[cut.totalLines-1]
		return cut.content + fmt.Sprintf("\n\n[Showing last %s of line %d (line is %s).]",
			formatSize(len(cut.content)), startLine, formatSize(len(lastLine)))
	case cut.byBytes:
		return cut.content + fmt.Sprintf("\n\n[Showing lines %d-%d of %d (50.0KB limit). Redirect output to a file to keep all of it.]",
			startLine, cut.totalLines, cut.totalLines)
	}
	return cut.content + fmt.Sprintf("\n\n[Showing lines %d-%d of %d. Redirect output to a file to keep all of it.]",
		startLine, cut.totalLines, cut.totalLines)
}

func appendStatus(text string, status string) string {
	if strings.TrimSpace(text) == "" {
		return status
	}
	return text + "\n\n" + status
}
