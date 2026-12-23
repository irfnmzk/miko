package thread

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	readPageBytes     = 16000
	readHeaderFormat  = "Thread for task %q (task %s), %s. Messages %d to %d of %d, oldest first:\n"
	readEarlierFormat = "\nEarlier messages: call read_thread with cursor %q.\n"
	readLaterFormat   = "\nMore messages: call read_thread with cursor %q.\n"
	readEndLine       = "\nThis is the end of the thread.\n"
	runningNow        = "working on a turn right now"
	notRunning        = "not working right now"
	waitingOnUser     = "waiting for the user to answer its card"
	readEmptyFormat   = "Thread for task %q (task %s), %s. It has no messages yet.\n"
)

var errBadCursor = errors.New("use a cursor that read_thread gave you, or leave it out for the latest messages")

type page struct {
	start int
	end   int
}

func (service *Service) Read(ctx context.Context, botID string, taskID string, cursor string) (string, error) {
	task, thread, err := service.threadOfTask(ctx, botID, taskID)
	if err != nil {
		return "", err
	}
	lines, err := service.options.Sessions.ThreadTranscript(ctx, thread.SessionID)
	if err != nil {
		return "", err
	}
	state := notRunning
	if service.options.Sessions.IsWaitingOnCard(thread.SessionID) {
		state = waitingOnUser
	} else if service.options.Sessions.IsRunning(thread.SessionID) {
		state = runningNow
	}
	if len(lines) == 0 {
		return fmt.Sprintf(readEmptyFormat, task.Title, task.ID, state), nil
	}
	selected, err := pageOf(lines, cursor)
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, readHeaderFormat, task.Title, task.ID, state, selected.start+1, selected.end, len(lines))
	for index := selected.start; index < selected.end; index++ {
		builder.WriteString(shorten(lines[index], readPageBytes) + "\n")
	}
	builder.WriteString(pageFooter(selected, len(lines), cursor == ""))
	return builder.String(), nil
}

func pageOf(lines []string, cursor string) (page, error) {
	if cursor == "" {
		return latestPage(lines), nil
	}
	start, err := strconv.Atoi(cursor)
	if err != nil || start < 0 || start >= len(lines) {
		return page{}, errBadCursor
	}
	return pageFrom(lines, start), nil
}

func latestPage(lines []string) page {
	start := len(lines)
	size := 0
	for start > 0 && (start == len(lines) || size+len(lines[start-1]) <= readPageBytes) {
		size += len(lines[start-1])
		start--
	}
	return page{start: start, end: len(lines)}
}

func pageFrom(lines []string, start int) page {
	end := start
	size := 0
	for end < len(lines) && (end == start || size+len(lines[end]) <= readPageBytes) {
		size += len(lines[end])
		end++
	}
	return page{start: start, end: end}
}

func pageFooter(selected page, total int, latest bool) string {
	if latest && selected.start > 0 {
		return fmt.Sprintf(readEarlierFormat, "0")
	}
	if selected.end < total {
		return fmt.Sprintf(readLaterFormat, strconv.Itoa(selected.end))
	}
	return readEndLine
}
