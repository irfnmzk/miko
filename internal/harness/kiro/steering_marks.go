package kiro

import (
	"regexp"
	"strings"
	"sync"
)

const (
	steeringMarkStart = "[STEERING steer-"
	longestSteerMark  = 1000
)

var steeringMark = regexp.MustCompile(`\[STEERING steer-[^\s:\]]+: [^\]]*\]\s*`)

type steeringMarks struct {
	mutex sync.Mutex
	held  map[string]string
}

func newSteeringMarks() *steeringMarks {
	return &steeringMarks{held: map[string]string{}}
}

func (marks *steeringMarks) clean(harnessSessionID string, chunk string) string {
	marks.mutex.Lock()
	defer marks.mutex.Unlock()
	text := steeringMark.ReplaceAllString(marks.held[harnessSessionID]+chunk, "")
	cut := unfinishedMarkAt(text)
	marks.held[harnessSessionID] = text[cut:]
	return text[:cut]
}

func (marks *steeringMarks) release(harnessSessionID string) string {
	marks.mutex.Lock()
	defer marks.mutex.Unlock()
	held := marks.held[harnessSessionID]
	delete(marks.held, harnessSessionID)
	return held
}

func unfinishedMarkAt(text string) int {
	start := strings.LastIndex(text, "[")
	if start < 0 || len(text)-start > longestSteerMark {
		return len(text)
	}
	tail := text[start:]
	if strings.Contains(tail, "]") {
		return len(text)
	}
	if strings.HasPrefix(tail, steeringMarkStart) || strings.HasPrefix(steeringMarkStart, tail) {
		return start
	}
	return len(text)
}
