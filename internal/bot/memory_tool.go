package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/mcp"
)

var memorySchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "target": {"type": "string", "enum": ["memory", "user"], "description": "user: who the user is and how they want you to work. memory: facts true in every conversation (environment, conventions, decisions)."},
    "operations": {
      "type": "array",
      "description": "Applied in order as one change; the size limit is checked on the result, so you can remove and add in the same call.",
      "items": {
        "type": "object",
        "properties": {
          "action": {"type": "string", "enum": ["add", "patch", "remove"]},
          "content": {"type": "string", "description": "The entry to add, or the new text of the patched entry. One short declarative fact."},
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
		Description: "Save what lasts across conversations, as short declarative facts (\"User prefers replies under two lines\", not \"Always reply briefly\"). Only facts the user said or showed, never guesses. A lesson about one kind of task belongs in that task's skill instead. Never store secrets.",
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
	return box.service.ChangeMemory(ctx, box.botID, input.Target, input.Operations)
}

func (service *Service) ChangeMemory(ctx context.Context, botID string, target string, operations []memoryOperation) (string, error) {
	book, known := bookFor(target)
	if !known {
		return "", errors.New(`target must be "memory" or "user"`)
	}
	service.memoryMutex.Lock()
	defer service.memoryMutex.Unlock()
	changed, err := applyOperations(service.readBook(ctx, botID, book), operations, book.limit)
	if err != nil {
		return "", err
	}
	if err := service.writeHomeFile(ctx, botID, book.file, joinEntries(changed)+"\n"); err != nil {
		return "", fmt.Errorf("save %s: %w", book.file, err)
	}
	return fmt.Sprintf("Saved. %s is %s. Do not repeat this change.", book.file, gauge(changed, book.limit)), nil
}
