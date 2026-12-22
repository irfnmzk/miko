package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	statusInProgress = "in_progress"
	statusCompleted  = "completed"
	statusFailed     = "failed"
)

type toolRunner struct {
	place    machinetools.Place
	botTools *botTools
	report   func(harness.ToolCall)
	builtIns map[string]machinetools.Tool
}

type preparedCall struct {
	call      toolCall
	eventID   string
	arguments json.RawMessage
	immediate *toolOutcome
}

func newToolRunner(place machinetools.Place, tools *botTools, report func(harness.ToolCall)) *toolRunner {
	builtIns := map[string]machinetools.Tool{}
	for _, tool := range machinetools.All() {
		builtIns[tool.Name] = tool
	}
	return &toolRunner{place: place, botTools: tools, report: report, builtIns: builtIns}
}

func (runner *toolRunner) declarations() []toolDeclaration {
	declared := []toolDeclaration{}
	for _, tool := range machinetools.All() {
		declared = append(declared, declarationOf(tool))
	}
	if runner.botTools != nil {
		declared = append(declared, runner.botTools.declared...)
	}
	return declared
}

func (runner *toolRunner) runAll(ctx context.Context, step int, calls []toolCall) []chatMessage {
	prepared := make([]preparedCall, len(calls))
	for index, call := range calls {
		prepared[index] = runner.prepare(ctx, step, call)
		runner.report(runner.startEvent(prepared[index]))
	}
	outcomes := make([]toolOutcome, len(calls))
	locks := newPathLocks()
	var group sync.WaitGroup
	for index := range prepared {
		group.Add(1)
		go func() {
			defer group.Done()
			outcomes[index] = runner.execute(ctx, prepared[index], locks)
			runner.report(runner.endEvent(prepared[index], outcomes[index]))
		}()
	}
	group.Wait()
	return resultMessages(calls, outcomes)
}

func (runner *toolRunner) failAll(step int, calls []toolCall, reason func(toolCall) string) []chatMessage {
	outcomes := make([]toolOutcome, len(calls))
	for index, call := range calls {
		outcomes[index] = failedOutcome(reason(call))
		prepared := preparedCall{call: call, eventID: eventID(step, call)}
		runner.report(runner.endEvent(prepared, outcomes[index]))
	}
	return resultMessages(calls, outcomes)
}

func (runner *toolRunner) prepare(ctx context.Context, step int, call toolCall) preparedCall {
	prepared := preparedCall{call: call, eventID: eventID(step, call)}
	if ctx.Err() != nil {
		prepared.immediate = &toolOutcome{Text: "Operation aborted", Failed: true}
		return prepared
	}
	if !runner.knows(call.Function.Name) {
		prepared.immediate = &toolOutcome{Text: fmt.Sprintf("Tool %s not found", call.Function.Name), Failed: true}
		return prepared
	}
	arguments, problem := normalizeArguments(call.Function.Arguments)
	if problem != "" {
		prepared.immediate = &toolOutcome{Text: fmt.Sprintf("Invalid arguments for tool %q: %s", call.Function.Name, problem), Failed: true}
		return prepared
	}
	prepared.arguments = arguments
	return prepared
}

func (runner *toolRunner) knows(name string) bool {
	if _, builtIn := runner.builtIns[name]; builtIn {
		return true
	}
	return runner.botTools != nil && runner.botTools.has(name)
}

func (runner *toolRunner) execute(ctx context.Context, prepared preparedCall, locks *pathLocks) toolOutcome {
	if prepared.immediate != nil {
		return *prepared.immediate
	}
	if ctx.Err() != nil {
		return failedOutcome("Operation aborted")
	}
	tool, builtIn := runner.builtIns[prepared.call.Function.Name]
	if !builtIn {
		return runner.botTools.call(ctx, prepared.call.Function.Name, prepared.arguments)
	}
	if tool.Kind == "edit" {
		unlock := locks.lock(runner.place.Resolve(machinetools.PathOf(prepared.arguments)))
		defer unlock()
	}
	return tool.Run(ctx, runner.place, prepared.arguments)
}

func (runner *toolRunner) startEvent(prepared preparedCall) harness.ToolCall {
	return harness.ToolCall{
		ID:        prepared.eventID,
		Title:     machinetools.Title(prepared.call.Function.Name, prepared.arguments),
		Kind:      runner.kindOf(prepared.call.Function.Name),
		Status:    statusInProgress,
		Input:     machinetools.Input(prepared.call.Function.Name, prepared.arguments, prepared.call.Function.Arguments),
		Locations: locationsOf(runner.place, prepared.arguments),
	}
}

func (runner *toolRunner) endEvent(prepared preparedCall, outcome toolOutcome) harness.ToolCall {
	event := harness.ToolCall{
		ID:     prepared.eventID,
		Title:  machinetools.Title(prepared.call.Function.Name, prepared.arguments),
		Kind:   runner.kindOf(prepared.call.Function.Name),
		Status: statusCompleted,
		Output: outcome.Text,
		Diffs:  outcome.Diffs,
	}
	if outcome.Failed {
		event.Status = statusFailed
	}
	return event
}

func (runner *toolRunner) kindOf(name string) string {
	return machinetools.KindOf(name)
}

func eventID(step int, call toolCall) string {
	return fmt.Sprintf("%d-%s", step, call.ID)
}

func resultMessages(calls []toolCall, outcomes []toolOutcome) []chatMessage {
	messages := make([]chatMessage, 0, len(calls)+1)
	var images []harness.Image
	for index, call := range calls {
		messages = append(messages, toolResultMessage(call.ID, outcomes[index].Text))
		images = append(images, outcomes[index].Images...)
	}
	if len(images) > 0 {
		messages = append(messages, userMessage(harness.Prompt{Text: toolImagesHeader, Images: images}))
	}
	return messages
}

func locationsOf(place machinetools.Place, arguments json.RawMessage) []string {
	if target := machinetools.PathOf(arguments); target != "" {
		return []string{place.Resolve(target)}
	}
	return nil
}

type pathLocks struct {
	mutex sync.Mutex
	byKey map[string]*sync.Mutex
}

func newPathLocks() *pathLocks {
	return &pathLocks{byKey: map[string]*sync.Mutex{}}
}

func (locks *pathLocks) lock(key string) func() {
	locks.mutex.Lock()
	lock, found := locks.byKey[key]
	if !found {
		lock = &sync.Mutex{}
		locks.byKey[key] = lock
	}
	locks.mutex.Unlock()
	lock.Lock()
	return lock.Unlock
}
