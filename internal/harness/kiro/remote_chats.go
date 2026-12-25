package kiro

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness/kiro/cloud"
)

const (
	chatSaveTimeout = 2 * time.Minute
	chatSaveWait    = 10 * time.Second
	chatKeptFor     = 30 * 24 * time.Hour
)

var errChatLost = errors.New("this chat is not in the sandbox and was never saved")

type chatSaves struct {
	folder  string
	one     sync.Mutex
	mutex   sync.Mutex
	running map[string]bool
	again   map[string]bool
	pending sync.WaitGroup
}

func newChatSaves(folder string) *chatSaves {
	return &chatSaves{folder: folder, running: map[string]bool{}, again: map[string]bool{}}
}

func (saves *chatSaves) path(chatID string) string {
	return filepath.Join(saves.folder, filepath.Base(chatID)+".tgz")
}

func (saves *chatSaves) begin(chatID string) bool {
	saves.mutex.Lock()
	defer saves.mutex.Unlock()
	if saves.running[chatID] {
		saves.again[chatID] = true
		return false
	}
	saves.running[chatID] = true
	saves.pending.Add(1)
	return true
}

func (saves *chatSaves) finish(chatID string) bool {
	saves.mutex.Lock()
	defer saves.mutex.Unlock()
	if saves.again[chatID] {
		delete(saves.again, chatID)
		return false
	}
	delete(saves.running, chatID)
	saves.pending.Done()
	return true
}

func (saves *chatSaves) wait(limit time.Duration) {
	finished := make(chan struct{})
	go func() {
		saves.pending.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(limit):
	}
}

func (saves *chatSaves) write(chatID string, archive []byte) error {
	if err := os.MkdirAll(saves.folder, 0o700); err != nil {
		return fmt.Errorf("make the saved chats folder: %w", err)
	}
	temporary := saves.path(chatID) + ".new"
	if err := os.WriteFile(temporary, archive, 0o600); err != nil {
		return fmt.Errorf("write the saved chat: %w", err)
	}
	if err := os.Rename(temporary, saves.path(chatID)); err != nil {
		return fmt.Errorf("keep the saved chat: %w", err)
	}
	return nil
}

func (saves *chatSaves) dropOlderThan(cutoff time.Time) {
	entries, err := os.ReadDir(saves.folder)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if information, err := entry.Info(); err == nil && information.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(saves.folder, entry.Name()))
		}
	}
}

func (kiro *Kiro) saveChatLater(chatID string) {
	running := kiro.currentRemote()
	if running == nil || kiro.chats == nil || !kiro.chats.begin(chatID) {
		return
	}
	go func() {
		for {
			if err := kiro.saveChat(running, chatID); err != nil {
				log.Printf("kiro chat %s keeps its last save: %v", chatID, err)
			}
			if kiro.chats.finish(chatID) {
				return
			}
		}
	}()
}

func (kiro *Kiro) saveChat(running *cloud.Running, chatID string) error {
	kiro.chats.one.Lock()
	defer kiro.chats.one.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), chatSaveTimeout)
	defer cancel()
	archive, err := running.SaveChat(ctx, chatID)
	if err != nil {
		return err
	}
	kiro.chats.dropOlderThan(time.Now().Add(-chatKeptFor))
	return kiro.chats.write(chatID, archive)
}

func (kiro *Kiro) ensureRemoteChat(ctx context.Context, chatID string) error {
	running := kiro.currentRemote()
	if running == nil || kiro.chats == nil {
		return nil
	}
	found, err := running.HasChat(ctx, chatID)
	if err != nil || found {
		return err
	}
	archive, err := os.ReadFile(kiro.chats.path(chatID))
	if errors.Is(err, os.ErrNotExist) {
		return errChatLost
	}
	if err != nil {
		return fmt.Errorf("read the saved chat: %w", err)
	}
	return running.RestoreChat(ctx, archive)
}

func (pool *Pool) IsAsleep(harnessSessionID string) bool {
	where, _ := splitSessionID(harnessSessionID)
	if where.computerID == "" {
		return false
	}
	agent := pool.existing(where)
	return agent == nil || !agent.isRunning()
}
