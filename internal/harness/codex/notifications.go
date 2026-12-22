package codex

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/irfnmzk/miko/internal/harness"
)

func (codex *Codex) HandleNotification(method string, params json.RawMessage) {
	if method == noticeRateLimits {
		codex.limits.updateFrom(params)
		return
	}
	var notice threadNotice
	if json.Unmarshal(params, &notice) != nil || notice.ThreadID == "" {
		return
	}
	current := codex.sessionOfThread(notice.ThreadID)
	if current == nil {
		return
	}
	for _, event := range current.handle(method, notice) {
		codex.emit(event)
	}
}

func (current *session) handle(method string, notice threadNotice) []harness.Event {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	translate, running := current.translate, current.current
	switch method {
	case noticeMessageDelta:
		return translate.textDelta(harness.EventTextDelta, notice.Delta)
	case noticeReasoningDelta:
		return translate.textDelta(harness.EventThoughtDelta, notice.Delta)
	case noticePlanUpdated:
		return translate.plan(notice.Plan)
	case noticeTokenUsage:
		return translate.tokens(notice.Usage)
	case noticeItemStarted:
		return current.itemStarted(notice.Item, running)
	case noticeItemCompleted:
		return current.itemCompleted(notice.Item)
	case noticeTurnStarted:
		if running != nil {
			running.adopt(notice.Turn.ID)
		}
	case noticeTurnCompleted:
		return current.turnCompleted(notice.Turn, running)
	}
	return nil
}

func (current *session) itemStarted(raw json.RawMessage, running *turn) []harness.Event {
	var item threadItem
	if json.Unmarshal(raw, &item) != nil {
		return nil
	}
	if item.Type == itemUserMessage && item.ClientID != "" && running != nil {
		running.steerTaken(item.ClientID)
		return nil
	}
	return current.translate.itemStarted(item)
}

func (current *session) itemCompleted(raw json.RawMessage) []harness.Event {
	var item threadItem
	if json.Unmarshal(raw, &item) != nil {
		return nil
	}
	return current.translate.itemCompleted(item)
}

func (current *session) turnCompleted(info turnInfo, running *turn) []harness.Event {
	if running == nil || !running.adopt(info.ID) {
		return nil
	}
	events := []harness.Event{}
	if info.Status != turnCompleted {
		events = current.translate.unfinishedTools()
	}
	running.complete(info)
	return events
}

func (codex *Codex) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	switch method {
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval", "item/permissions/requestApproval":
		return map[string]any{"decision": "decline"}, nil
	case "execCommandApproval", "applyPatchApproval":
		return map[string]any{"decision": "denied"}, nil
	case "mcpServer/elicitation/request":
		return map[string]any{"action": "decline"}, nil
	}
	return nil, fmt.Errorf("miko does not answer codex's %s; ask in your reply instead", method)
}
