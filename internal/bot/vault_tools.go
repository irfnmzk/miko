package bot

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/vault"
)

var requestSecretSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The secret's name: lowercase letters, digits and dashes, like github or aws-prod. Asking again for a name you have replaces its fields."},
    "fields": {
      "type": "array",
      "description": "The fields the user fills in, as env var names like GH_TOKEN or AWS_ACCESS_KEY_ID. Set file for values a tool reads from a file, like a service account JSON. Website logins go through request_login instead.",
      "items": {
        "type": "object",
        "properties": {
          "name": {"type": "string", "description": "An env var name like GH_TOKEN."},
          "file": {"type": "boolean", "description": "True when the value goes in a file and the env var holds its path."}
        },
        "required": ["name"]
      }
    }
  },
  "required": ["name", "fields"]
}`)

var requestLoginSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The login's name: lowercase letters, digits and dashes, like x-com or instagram-harbor-studio. Asking again for a name you have replaces it."},
    "site": {"type": "string", "description": "The website the login is for, like instagram.com or https://x.com. The user never types it."},
    "totp": {"type": "boolean", "description": "True only when the user said the account uses an authenticator app code; the form then also asks for its setup key."}
  },
  "required": ["name", "site"]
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
		{Name: "request_login", Description: "Ask the user to save a website login in your vault through a secure form card: you give the site, they type only the username and password. It waits and returns once they save it or close the form; then use sign_in. Never ask for passwords or codes in the chat.", InputSchema: requestLoginSchema},
		{Name: "request_secret", Description: "Ask the user to save keys or tokens (an API key, a credential file) in your vault through a secure form card; you name the fields, they type only the values. Check list_secrets first. It waits and returns once they save it or close the form; then use_secret arms it. Never ask for keys in the chat.", InputSchema: requestSecretSchema},
		{Name: "use_secret", Description: "Arm a secret's env fields (like GH_TOKEN) for the rest of this turn: every command you run gets them as env vars, and file fields as a path to a file. git push to GitHub uses GH_TOKEN by itself. The user may first see an approval card; if so, it returns once they answer. Never print the values.", InputSchema: secretNameSchema},
		{Name: "sign_in", Description: "Sign in to a website in your browser with a secret that has site, username and password (and totp for the code). Open the site's sign-in page first. miko types the login only when the page is on the secret's site. The user may first see an approval card; if so, it returns once they answer.", InputSchema: secretNameSchema},
	}
}

func (box toolbox) callVaultTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	secrets := box.service.options.Vault
	if secrets == nil {
		return "", errors.New("the vault is not available")
	}
	if name == "list_secrets" {
		return secrets.ListForBot(ctx, box.botID)
	}
	ctx, err := box.vaultChat(ctx)
	if err != nil {
		return "", err
	}
	if name == "request_login" {
		var input struct {
			Name string `json:"name"`
			Site string `json:"site"`
			TOTP bool   `json:"totp"`
		}
		if err := json.Unmarshal(arguments, &input); err != nil {
			return "", errors.New("arguments must be an object with a name and a site")
		}
		return secrets.RequestLogin(ctx, box.botID, input.Name, input.Site, input.TOTP)
	}
	if name == "request_secret" {
		var input struct {
			Name   string            `json:"name"`
			Fields []api.SecretField `json:"fields"`
		}
		if err := json.Unmarshal(arguments, &input); err != nil {
			return "", errors.New("arguments must be an object with a name and a list of fields")
		}
		return secrets.RequestSecret(ctx, box.botID, input.Name, input.Fields)
	}
	var input struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a name")
	}
	if name == "sign_in" {
		return secrets.SignIn(ctx, box.botID, input.Name)
	}
	return secrets.UseSecret(ctx, box.botID, input.Name)
}

func (box toolbox) vaultChat(ctx context.Context) (context.Context, error) {
	bot, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return ctx, err
	}
	chat := vault.Chat{
		ChatSessionID: box.service.cardChat(ctx, bot),
		BotSessionID:  box.service.botSession(ctx, bot),
		CardPosted:    func(text string) { box.service.tellMainChatAboutCard(ctx, box.botID, text) },
	}
	return vault.WithChat(ctx, chat), nil
}
