package bot

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/mcp"
)

var requestSecretSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The secret's name: lowercase letters, digits and dashes, like x-com, github or aws-prod. Asking again for a name you have replaces its fields."},
    "fields": {
      "type": "array",
      "description": "The fields the user fills in. For a website login: site, username, password, and totp when it has an authenticator code. For a CLI: env var names like GH_TOKEN or AWS_ACCESS_KEY_ID. Set file for values a tool reads from a file, like a service account JSON.",
      "items": {
        "type": "object",
        "properties": {
          "name": {"type": "string", "description": "site, username, password, totp, or an env var name like GH_TOKEN."},
          "file": {"type": "boolean", "description": "True when the value goes in a file and the env var holds its path."}
        },
        "required": ["name"]
      }
    }
  },
  "required": ["name", "fields"]
}`)

var secretNameSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The secret's name, as list_secrets shows it."}
  },
  "required": ["name"]
}`)

func vaultTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "list_secrets", Description: "List the secrets in your vault: each name, its site and its field names. Values are never shown.", InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`)},
		{Name: "request_secret", Description: "Ask the user to save a secret (a login, an API key, a credential file) in your vault through a secure form card. Never ask for passwords, keys or codes in the chat. Write why you need it in your short message first; call this last and end your turn.", InputSchema: requestSecretSchema},
		{Name: "use_secret", Description: "Arm a secret's env fields (like GH_TOKEN) for the rest of this turn: every command you run gets them as env vars, and file fields as a path to a file. git push to GitHub uses GH_TOKEN by itself. The user may first see an approval card; if so, end your turn and wait. Never print the values.", InputSchema: secretNameSchema},
		{Name: "sign_in", Description: "Sign in to a website in your browser with a secret that has site, username and password (and totp for the code). Open the site's sign-in page first. miko types the login only when the page is on the secret's site. The user may first see an approval card; if so, end your turn and wait.", InputSchema: secretNameSchema},
	}
}

func (box toolbox) callVaultTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	vault := box.service.options.Vault
	if vault == nil {
		return "", errors.New("the vault is not available")
	}
	if name == "list_secrets" {
		return vault.ListForBot(ctx, box.botID)
	}
	if name == "request_secret" {
		var input struct {
			Name   string            `json:"name"`
			Fields []api.SecretField `json:"fields"`
		}
		if err := json.Unmarshal(arguments, &input); err != nil {
			return "", errors.New("arguments must be an object with a name and a list of fields")
		}
		return vault.RequestSecret(ctx, box.botID, input.Name, input.Fields)
	}
	var input struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a name")
	}
	if name == "sign_in" {
		return vault.SignIn(ctx, box.botID, input.Name)
	}
	return vault.UseSecret(ctx, box.botID, input.Name)
}
