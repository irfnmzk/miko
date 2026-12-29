package bot

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/irfnmzk/miko/internal/api"
	"strings"

	"github.com/irfnmzk/miko/internal/connection"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/session"
)

var findToolsSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "query": {"type": "string", "description": "A few words for what you want to do, like: create issue, unread email, list repositories."}
  },
  "required": ["query"]
}`)

var useToolSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "The tool name exactly as find_tools gave it, like linear__create_issue."},
    "arguments": {"type": "object", "description": "The tool's arguments, matching the inputSchema from find_tools."}
  },
  "required": ["name"]
}`)

var proposeConnectionSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "url": {"type": "string", "description": "The MCP server URL, from the vendor's own docs or from the user. https only."},
    "service": {"type": "string", "description": "The service's name as the user knows it, like Gmail or Linear."},
    "reason": {"type": "string", "description": "What you need it for, in a few words, like: to read your issues."},
    "found_at": {"type": "string", "description": "The page where you found the URL, or \"the user\" if they gave it."}
  },
  "required": ["url", "service", "reason"]
}`)

var requestSignInSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "url": {"type": "string", "description": "The https sign-in link a tool gave you."},
    "service": {"type": "string", "description": "The app to sign in to, like Gmail or GitHub."},
    "reason": {"type": "string", "description": "What you need it for, in a few words."}
  },
  "required": ["url", "service"]
}`)

func connectionTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "find_tools", Description: "Search the tools of the outside services connected for you (like GitHub, Linear, Notion, Gmail). Returns matching tools with their input schemas. Search before saying you cannot do something with an outside service. Search for the action, not the service alone: \"create issue\", not \"Linear\".", InputSchema: findToolsSchema},
		{Name: "use_tool", Description: "Call one outside tool found with find_tools. Some tools first show the user an approval card with Always allow and Deny, so write your short message before calling it; it returns once they answer. Once always allowed, a tool runs without asking.", InputSchema: useToolSchema},
		{Name: "request_sign_in", Description: "Show the user a sign-in link as a card with a Sign in button instead of pasting it in the chat: a link from an outside tool (for example Composio), or the browser or device-code link of a CLI login like gh auth login --web. Reason finishes the sentence 'Please sign in to <service> …': what it is for, or 'with code ABCD-1234' when the user must enter a one-time code. It waits and returns when they are done or skip; then check that the sign-in worked.", InputSchema: requestSignInSchema},
		{Name: "propose_connection", Description: "Ask the user to connect an outside service through its MCP server, or to give you access to one already connected. Shows a card with Connect, where the user signs in; it waits and returns once they answer. Never ask for keys or passwords in the chat.", InputSchema: proposeConnectionSchema},
	}
}

func (box toolbox) callConnectionTool(ctx context.Context, name string, arguments json.RawMessage) (mcp.Result, error) {
	if box.service.options.Connections == nil {
		return mcp.Result{}, errors.New("connections are not available")
	}
	switch name {
	case "find_tools":
		return textOrError(box.findTools(ctx, arguments))
	case "use_tool":
		return box.useTool(ctx, arguments)
	case "request_sign_in":
		return textOrError(box.requestSignIn(ctx, arguments))
	}
	return textOrError(box.proposeConnection(ctx, arguments))
}

func (box toolbox) findTools(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a query string")
	}
	return box.service.options.Connections.FindTools(ctx, box.botID, input.Query)
}

func (box toolbox) useTool(ctx context.Context, arguments json.RawMessage) (mcp.Result, error) {
	var input struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return mcp.Result{}, errors.New("arguments must be an object with a name and arguments")
	}
	if len(input.Arguments) == 0 {
		input.Arguments = json.RawMessage(`{}`)
	}
	guest := box.service.inGuestTurn(ctx, box.botID)
	outcome, err := box.service.options.Connections.UseTool(ctx, box.botID, input.Name, input.Arguments, guest)
	if err != nil {
		return mcp.Result{}, err
	}
	if outcome.NeedsApproval {
		call := &session.HeldToolCall{Tool: input.Name, Arguments: input.Arguments, Icon: outcome.Icon, CanAlwaysAllow: !guest}
		return textOrError(cardEndTurn, box.service.postToolApproval(ctx, box.botID, outcome.Approval, call))
	}
	return mcp.Result{Text: outcome.Result.Text, Image: outcome.Result.Image, ImageType: outcome.Result.ImageType}, nil
}

func (box toolbox) proposeConnection(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		URL     string `json:"url"`
		Service string `json:"service"`
		Reason  string `json:"reason"`
		FoundAt string `json:"found_at"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a url, a service and a reason")
	}
	if strings.TrimSpace(input.Service) == "" {
		return "", errors.New("name the service as the user knows it in service, like Gmail or Linear, then call again")
	}
	bot, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return "", err
	}
	reply, err := box.service.options.Connections.Propose(ctx, connection.ProposalRequest{
		BotID:         box.botID,
		BotSessionID:  box.service.botSession(ctx, bot),
		ChatSessionID: box.service.cardChat(ctx, bot),
		URL:           input.URL,
		Service:       input.Service,
		Reason:        input.Reason,
		FoundAt:       input.FoundAt,
	})
	if err == nil {
		box.service.tellMainChatAboutCard(ctx, box.botID, "connect "+input.Service)
	}
	return reply, err
}

func (box toolbox) requestSignIn(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		URL     string `json:"url"`
		Service string `json:"service"`
		Reason  string `json:"reason"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a url and a service")
	}
	link, err := connection.CheckSignInLink(input.URL, input.Service, input.Reason)
	if err != nil {
		return "", err
	}
	bot, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return "", err
	}
	chatSessionID := box.service.cardChat(ctx, bot)
	request := session.CardRequest{ChatSessionID: chatSessionID, BotSessionID: box.service.botSession(ctx, bot), BotID: box.botID, Text: signInCardText(link), SignIn: &link}
	if _, err := box.service.options.Sessions.RequestSignIn(ctx, request); err != nil {
		return "", err
	}
	box.service.tellMainChatAboutCard(ctx, box.botID, "sign in to "+link.Service)
	box.service.publish(ctx, bot)
	return cardEndTurn, nil
}

func (service *Service) postToolApproval(ctx context.Context, botID string, text string, call *session.HeldToolCall) error {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	chatSessionID := service.cardChat(ctx, bot)
	request := session.CardRequest{ChatSessionID: chatSessionID, BotSessionID: service.botSession(ctx, bot), BotID: botID, Text: text, ToolCall: call}
	if _, err := service.options.Sessions.RequestApproval(ctx, request); err != nil {
		return err
	}
	service.tellMainChatAboutCard(ctx, botID, text)
	service.publish(ctx, bot)
	return nil
}

func (service *Service) RunApprovedToolCall(ctx context.Context, botID string, call session.HeldToolCall) string {
	if call.Tool == pcCommandTool && service.options.Computers != nil {
		return service.runApprovedPCCommand(ctx, botID, call.Arguments)
	}
	if service.options.Connections == nil {
		return "It did not run: connections are not available."
	}
	if call.AlwaysAllowed {
		if err := service.options.Connections.AlwaysAllow(ctx, botID, call.Tool); err != nil {
			return "It did not run: " + err.Error()
		}
	}
	return service.options.Connections.RunApproved(ctx, botID, call.Tool, call.Arguments)
}

func (service *Service) connectionsText(ctx context.Context, botID string) string {
	if service.options.Connections == nil {
		return ""
	}
	return service.options.Connections.Summary(ctx, botID)
}

func (service *Service) ConnectionsChanged(ctx context.Context, botID string, chatSessionID string) {
	if record, err := service.options.Store.Bot(ctx, botID); err == nil {
		service.publish(ctx, record)
	}
	if chatSessionID != "" {
	}
}

func signInCardText(link api.SignInLink) string {
	if link.Reason == "" {
		return "Please sign in to " + link.Service
	}
	return "Please sign in to " + link.Service + " " + link.Reason
}
