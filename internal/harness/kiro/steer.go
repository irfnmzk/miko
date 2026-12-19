package kiro

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	methodSteer       = "_session/steer"
	methodClearSteer  = "_session/steer/clear"
	clearSteerTimeout = 5 * time.Second
)

var errSteerNotQueued = errors.New("kiro did not queue the message")

type steerParams struct {
	SessionID string `json:"sessionId"`
	Message   string `json:"message,omitempty"`
}

type steerResult struct {
	Queued    bool   `json:"queued"`
	MessageID string `json:"messageId"`
}

type clearSteerResult struct {
	MessageIDs []string `json:"messageIds"`
}

func (kiro *Kiro) CanSteer() bool {
	return true
}

func (kiro *Kiro) Steer(ctx context.Context, harnessSessionID string, text string) error {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return err
	}
	var result steerResult
	if err := connection.Call(ctx, methodSteer, steerParams{SessionID: harnessSessionID, Message: text}, &result); err != nil {
		return fmt.Errorf("steer kiro session: %w", err)
	}
	if !result.Queued {
		return errSteerNotQueued
	}
	kiro.rememberSteer(harnessSessionID, result.MessageID, text)
	kiro.moveCommandsToBackground(ctx, harnessSessionID)
	return nil
}

func (kiro *Kiro) rememberSteer(harnessSessionID string, messageID string, text string) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	if kiro.steers[harnessSessionID] == nil {
		kiro.steers[harnessSessionID] = map[string]string{}
	}
	kiro.steers[harnessSessionID][messageID] = text
}

func (kiro *Kiro) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	kiro.state.Lock()
	sent := kiro.steers[harnessSessionID]
	delete(kiro.steers, harnessSessionID)
	kiro.state.Unlock()
	if len(sent) == 0 {
		return nil
	}
	connection, err := kiro.connection(ctx)
	if err != nil {
		return nil
	}
	clearContext, cancel := context.WithTimeout(ctx, clearSteerTimeout)
	defer cancel()
	var result clearSteerResult
	if err := connection.Call(clearContext, methodClearSteer, steerParams{SessionID: harnessSessionID}, &result); err != nil {
		return nil
	}
	untaken := []string{}
	for _, messageID := range result.MessageIDs {
		if text, found := sent[messageID]; found {
			untaken = append(untaken, text)
		}
	}
	return untaken
}
