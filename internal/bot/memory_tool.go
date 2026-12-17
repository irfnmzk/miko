package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/mcp"
)

var memorySchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "target": {"type": "string", "enum": ["memory", "user", "soul"], "description": "user: who the user is and how they want you to work. memory: facts true in every conversation (environment, conventions, decisions). soul: your voice, character and values, replaced whole with one replace operation."},
    "operations": {
      "type": "array",
      "description": "Applied in order as one change; the size limit is checked on the result, so you can remove and add in the same call.",
      "items": {
        "type": "object",
        "properties": {
          "action": {"type": "string", "enum": ["add", "patch", "remove", "replace"], "description": "add, patch and remove work on memory and user entries; replace sets the whole soul."},
          "content": {"type": "string", "description": "The entry to add, the new text of the patched entry, or the whole new soul. An entry is one short declarative fact."},
          "old_text": {"type": "string", "description": "For patch and remove: a unique part of the entry to change."}
        },
        "required": ["action"]
      }
    }
  },
  "required": ["target", "operations"]
}`)

func memoryTool() mcp.Tool {
	return mcp.Tool{
		Name:        "memory",
		Description: "Save what lasts across conversations, as short declarative facts (\"User prefers replies under two lines\", not \"Always reply briefly\"). Only facts the user said or showed, never guesses. A lesson about one kind of task belongs in that task's skill instead. Never store secrets. Target soul rewrites your voice, character and values.",
		InputSchema: memorySchema,
	}
}

func (box toolbox) callMemory(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Target     string            `json:"target"`
		Operations []memoryOperation `json:"operations"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with target and operations")
	}
	if box.threadID != "" && strings.TrimSpace(input.Target) == identitySoul {
		return "", errMainChatOnly
	}
	return box.service.ChangeMemory(ctx, box.botID, input.Target, input.Operations)
}

func (service *Service) ChangeMemory(ctx context.Context, botID string, target string, operations []memoryOperation) (string, error) {
	if strings.TrimSpace(target) == identitySoul {
		return service.changeSoul(ctx, botID, operations)
	}
	book, known := bookFor(target)
	if !known {
		return "", errors.New(`target must be "memory", "user" or "soul"`)
	}
	service.memoryMutex.Lock()
	defer service.memoryMutex.Unlock()
	changed, err := applyOperations(service.readBook(ctx, botID, book), operations, book.limit)
	if err != nil {
		return "", err
	}
	if err := service.saveIdentity(ctx, botID, book.target, joinEntries(changed), sourceBot); err != nil {
		return "", fmt.Errorf("save %s: %w", book.target, err)
	}
	return fmt.Sprintf("Saved. %s is %s. Do not repeat this change.", book.title, gauge(changed, book.limit)), nil
}

func (service *Service) changeSoul(ctx context.Context, botID string, operations []memoryOperation) (string, error) {
	if len(operations) != 1 || operations[0].Action != "replace" {
		return "", errors.New(`the soul takes exactly one operation: {"action": "replace", "content": "<the whole new soul>"}`)
	}
	soul := strings.TrimSpace(operations[0].Content)
	if soul == "" {
		return "", errors.New("content is empty; write the whole soul")
	}
	if size := utf8.RuneCountInString(soul); size > soulCharLimit {
		return "", fmt.Errorf("that would be %d of %d characters. Nothing was saved. Shorten it and replace again", size, soulCharLimit)
	}
	service.memoryMutex.Lock()
	defer service.memoryMutex.Unlock()
	if err := service.saveIdentity(ctx, botID, identitySoul, soul, sourceBot); err != nil {
		return "", fmt.Errorf("save soul: %w", err)
	}
	return fmt.Sprintf("Saved. Your soul is %d of %d characters. Do not repeat this change.", utf8.RuneCountInString(soul), soulCharLimit), nil
}
