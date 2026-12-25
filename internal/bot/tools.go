package bot

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/session"
)

const (
	maxJobCharacters    = 8000
	maxReasonCharacters = 500
	sourceBot           = "bot"
	sourceRestored      = "restored"
)

var setJobSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "job": {"type": "string", "description": "Your complete job, in plain words, as it should read from now on."}
  },
  "required": ["job"]
}`)

var setNameSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "Your new name, as the user wants to call you."}
  },
  "required": ["name"]
}`)

var requestTakeoverSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "reason": {"type": "string", "description": "What the user should do on your screen, in one short sentence, for example: Solve the captcha on the GitHub sign-up page."}
  },
  "required": ["reason"]
}`)

const requestTakeoverDescription = "Ask the user to take over your computer screen for a step only a person can do: a captcha, a passkey, an SMS code or a payment. For signing in it is the last resort: first try the vault (sign_in), a sign-in link (request_sign_in) and request_login. Shows a card in the chat and waits; it returns when the user is done or skips. Never ask the user to type passwords or codes in the chat. Only one request is open at a time: asking again replaces the open one. A request expires unanswered after 30 minutes."

type toolbox struct {
	service      *Service
	botID        string
	threadID     string
	runSessionID string
}

func (service *Service) ResolveTools(token string) (mcp.Toolbox, bool) {
	owner, found := service.ownerOfToken(token)
	if !found {
		return nil, false
	}
	service.countToolVisit(token)
	return toolbox{service: service, botID: owner.botID, threadID: owner.threadID, runSessionID: owner.runSessionID}, true
}

func (box toolbox) Tools() []mcp.Tool {
	tools := box.ownTools()
	if box.threadID == "" {
		tools = append(tools, setJobTool())
	}
	tools = append(tools, box.threadTools()...)
	if box.threadID != "" || box.runSessionID != "" {
		tools = append(tools, messageMainChatTool())
	}
	return tools
}

func setJobTool() mcp.Tool {
	return mcp.Tool{
		Name:        "set_job",
		Description: "Save your job: what the user wants you to do for them over time, in plain words. Call it when the user first tells you your job and whenever they change how you should work from now on, not for a one-off request. Pass the complete job each time, because it replaces the old one. It takes effect immediately.",
		InputSchema: setJobSchema,
	}
}

func (box toolbox) ownTools() []mcp.Tool {
	tools := []mcp.Tool{{
		Name:        "set_name",
		Description: "Change your name. Call it when the user gives you a name or asks you to change it. It shows in the user's sidebar at once.",
		InputSchema: setNameSchema,
	}, {
		Name:        "request_takeover",
		Description: requestTakeoverDescription,
		InputSchema: requestTakeoverSchema,
	}, {
		Name:        "cancel_takeover",
		Description: "Withdraw your open request for the user to take over your screen, when you no longer need them: you found another way, or the user said never mind. The card closes as cancelled.",
		InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`),
	}}
	tools = append(tools, memoryTool(), messageBotTool(), readMikoSkillTool())
	tools = append(tools, screenTools()...)
	tools = append(tools, routineTools()...)
	tools = append(tools, watcherTools()...)
	tools = append(tools, computerTools()...)
	tools = append(tools, backgroundTools()...)
	tools = append(tools, worktreeTools()...)
	tools = append(tools, box.taskTools()...)
	tools = append(tools, connectionTools()...)
	tools = append(tools, vaultTools()...)
	return append(tools, historyTools()...)
}

func (box toolbox) Call(ctx context.Context, name string, arguments json.RawMessage) (mcp.Result, error) {
	ctx, hold := session.WithCardHold(box.inThread(ctx))
	result, err := box.call(ctx, name, arguments)
	if answer, answered := box.service.options.Sessions.AwaitCard(ctx, hold, false); answered {
		return mcp.TextResult(answer.Note), nil
	}
	return result, err
}

func (box toolbox) call(ctx context.Context, name string, arguments json.RawMessage) (mcp.Result, error) {
	switch name {
	case "set_job":
		if box.threadID != "" {
			return textOrError("", errMainChatOnly)
		}
		return textOrError(box.setJob(ctx, arguments))
	case "set_name":
		return textOrError(box.setName(ctx, arguments))
	case "memory":
		return textOrError(box.callMemory(ctx, arguments))
	case "read_miko_skill":
		var input struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(arguments, &input); err != nil {
			return mcp.Result{}, errors.New("arguments must be an object with a name string")
		}
		return textOrError(readMikoSkill(input.Name, box.service.onPC(ctx, box.botID)))
	case "message_bot":
		return textOrError(box.callMessageBot(ctx, arguments))
	case "request_takeover":
		return textOrError(box.requestTakeover(ctx, arguments))
	case "cancel_takeover":
		return textOrError(box.cancelTakeover(ctx))
	case "computer_observe":
		return box.observeScreen(ctx, arguments)
	case "computer_act":
		return box.actOnScreen(ctx, arguments)
	case "search_history":
		return textOrError(box.searchHistory(ctx, arguments))
	case "read_history":
		return textOrError(box.readHistory(ctx, arguments))
	case "create_routine", "update_routine", "delete_routine", "list_routines":
		return textOrError(box.callRoutineTool(ctx, name, arguments))
	case "run_in_background", "list_background", "read_background", "kill_background":
		return textOrError(box.callBackgroundTool(ctx, name, arguments))
	case "list_computers", "request_computer":
		return textOrError(box.callComputerTool(ctx, name, arguments))
	case "create_watcher", "update_watcher", "delete_watcher", "list_watchers":
		return textOrError(box.callWatcherTool(ctx, name, arguments))
	case "add_task", "update_task", "list_tasks", "request_approval", "ask_user":
		return textOrError(box.callTaskTool(ctx, name, arguments))
	case "find_tools", "use_tool", "propose_connection", "request_sign_in":
		return box.callConnectionTool(ctx, name, arguments)
	case "list_secrets", "request_login", "request_secret", "use_secret", "sign_in":
		return textOrError(box.callVaultTool(ctx, name, arguments))
	case "message_main_chat":
		return textOrError(box.messageMainChat(ctx, arguments))
	case "open_worktree", "close_worktree":
		return textOrError(box.callWorktreeTool(ctx, name, arguments))
	case "start_thread", "message_thread", "read_thread", "stop_thread", "clean_up_thread":
		return textOrError(box.callThreadTool(ctx, name, arguments))
	}
	return mcp.Result{}, mcp.ErrUnknownTool
}

func textOrError(text string, err error) (mcp.Result, error) {
	return mcp.TextResult(text), err
}

func (box toolbox) requestTakeover(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a reason string")
	}
	if err := box.service.RequestTakeover(ctx, box.botID, input.Reason); err != nil {
		return "", err
	}
	return "The user sees your request. Stop now and end your turn without another message; you get a new message when they are done or skip.", nil
}

func (box toolbox) setJob(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Job string `json:"job"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a job string")
	}
	if err := box.service.SetJob(ctx, box.botID, input.Job); err != nil {
		return "", err
	}
	return "Saved. This is your job from now on.", nil
}

func (box toolbox) setName(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a name string")
	}
	name, err := box.service.SetName(ctx, box.botID, input.Name)
	if err != nil {
		return "", err
	}
	return "Saved. Your name is " + name + " from now on.", nil
}

func (service *Service) SetName(ctx context.Context, botID string, requested string) (string, error) {
	name, err := checkBotName(requested)
	if err != nil {
		return "", err
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	if record.Name == name {
		return name, nil
	}
	record.Name = name
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateBot(ctx, record); err != nil {
		return "", err
	}
	service.publish(ctx, record)
	return name, nil
}

func (service *Service) SetJob(ctx context.Context, botID string, job string) error {
	job = strings.TrimSpace(job)
	if job == "" {
		return errors.New("the job is empty")
	}
	if len(job) > maxJobCharacters {
		return errors.New("the job is too long; keep it under 8000 characters")
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	current, err := service.options.Store.CurrentJob(ctx, botID)
	if err != nil {
		return err
	}
	if current.Text == job {
		return nil
	}
	version, err := service.addJobVersion(ctx, record, job, sourceBot)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	if _, known := service.injected[botID]; known {
		service.injected[botID] = version
	}
	service.mutex.Unlock()
	service.publish(ctx, record)
	return nil
}

func (service *Service) RequestTakeover(ctx context.Context, botID string, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return errors.New("the reason is empty")
	}
	if len(reason) > maxReasonCharacters {
		return errors.New("the reason is too long; keep it under 500 characters")
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	service.wakeForTakeover(ctx, botID)
	chatSessionID := service.cardChat(ctx, record)
	_, err = service.options.Sessions.RequestTakeover(ctx, session.TakeoverRequest{
		ChatSessionID: chatSessionID,
		BotSessionID:  service.botSession(ctx, record),
		BotID:         botID,
		Reason:        reason,
	})
	if err != nil {
		return err
	}
	service.tellMainChatAboutCard(ctx, botID, "take over the screen: "+reason)
	service.publish(ctx, record)
	return nil
}

func (box toolbox) cancelTakeover(ctx context.Context) (string, error) {
	record, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return "", err
	}
	_, err = box.service.options.Sessions.CancelTakeovers(ctx, record.SessionID)
	if err != nil {
		return "", err
	}
	box.service.publish(ctx, record)
	return "Withdrawn. The card is closed.", nil
}
