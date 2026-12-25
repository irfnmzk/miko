package background

import (
	"fmt"
	"strings"
	"time"
)

func endedText(job Job, output string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Your background command %s (%s) ended with exit code %d after %s.\n", job.ID, job.Label, job.ExitCode, Duration(job.EndedAt.Sub(job.StartedAt)))
	if strings.TrimSpace(output) == "" {
		builder.WriteString("It printed nothing.\n")
	} else {
		fmt.Fprintf(&builder, "Its last lines:\n```\n%s\n```\n", output)
	}
	builder.WriteString("Tell the user the result in one or two short lines, then carry on with the work that waited for it.")
	return builder.String()
}

func stoppedText(job Job, output string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "The user stopped your background command %s (%s) after %s.\n", job.ID, job.Label, Duration(job.EndedAt.Sub(job.StartedAt)))
	if strings.TrimSpace(output) != "" {
		fmt.Fprintf(&builder, "Its last lines:\n```\n%s\n```\n", output)
	}
	builder.WriteString("Do not start it again unless the user asks; if the stop leaves work unfinished, say so in one short line.")
	return builder.String()
}

func (job Job) StoppedByUser() bool {
	return job.StoppedBy == stoppedByUser
}

func Describe(job Job, now time.Time) string {
	line := fmt.Sprintf("%s · %s · `%s` · ", job.ID, job.Label, shorten(job.Line, 120))
	switch {
	case job.Running:
		return line + "running for " + Duration(now.Sub(job.StartedAt))
	case job.StoppedBy == stoppedByUser:
		return line + "stopped by the user"
	case job.Killed:
		return line + "killed"
	}
	return line + fmt.Sprintf("ended with exit code %d after %s", job.ExitCode, Duration(job.EndedAt.Sub(job.StartedAt)))
}

func Duration(length time.Duration) string {
	length = length.Round(time.Second)
	if length < time.Minute {
		return fmt.Sprintf("%ds", int(length.Seconds()))
	}
	minutes := int(length.Minutes())
	seconds := int(length.Seconds()) % 60
	if minutes < 60 {
		return fmt.Sprintf("%dm%02ds", minutes, seconds)
	}
	return fmt.Sprintf("%dh%02dm", minutes/60, minutes%60)
}

func lastLines(output string, count int) string {
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if count > 0 && len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	return strings.Join(lines, "\n")
}

func shorten(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}
