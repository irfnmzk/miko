package miko

import (
	"strings"
	"unicode"
)

type reasoningGate struct {
	held   strings.Builder
	opened bool
	send   func(text string)
}

func newReasoningGate(send func(text string)) *reasoningGate {
	return &reasoningGate{send: send}
}

func (gate *reasoningGate) add(text string) {
	if gate.opened {
		gate.send(text)
		return
	}
	gate.held.WriteString(text)
	if isPlaceholderReasoning(gate.held.String()) {
		return
	}
	gate.opened = true
	gate.send(gate.held.String())
	gate.held.Reset()
}

func isPlaceholderReasoning(text string) bool {
	for _, character := range text {
		if character != '.' && character != '…' && !unicode.IsSpace(character) {
			return false
		}
	}
	return true
}
