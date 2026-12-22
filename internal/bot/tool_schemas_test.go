package bot

import (
	"encoding/json"
	"testing"
)

func TestEveryBotToolHasAValidJSONSchema(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	for _, owner := range []toolOwner{{botID: created.ID}, {botID: created.ID, threadID: started.ID}} {
		tools := toolsOf(t, test, owner).Tools()
		for _, tool := range tools {
			if !json.Valid(tool.InputSchema) {
				t.Errorf("%s has an invalid schema: %s", tool.Name, tool.InputSchema)
			}
		}
		if _, err := json.Marshal(tools); err != nil {
			t.Errorf("the tool list does not encode: %v", err)
		}
	}
}
