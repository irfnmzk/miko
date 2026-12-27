package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/irfnmzk/miko/internal/access"
	"github.com/irfnmzk/miko/internal/account"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/auth"
	"github.com/irfnmzk/miko/internal/background"
	"github.com/irfnmzk/miko/internal/bot"
	"github.com/irfnmzk/miko/internal/connection"
	"github.com/irfnmzk/miko/internal/endpoint"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/kiro"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
	"github.com/irfnmzk/miko/internal/harness/miko"
	"github.com/irfnmzk/miko/internal/inbox"
	"github.com/irfnmzk/miko/internal/instance"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/push"
	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/section"
	"github.com/irfnmzk/miko/internal/server"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/setup"
	"github.com/irfnmzk/miko/internal/sharing"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
	"github.com/irfnmzk/miko/internal/usage"
	"github.com/irfnmzk/miko/internal/vault"
	"github.com/irfnmzk/miko/internal/watcher"
	"github.com/irfnmzk/miko/internal/worktree"
	"github.com/irfnmzk/miko/web"
)

type Settings struct {
	Home                  string
	Listen                func() (net.Listener, error)
	AllowedHosts          []string
	KiroCommand           string
	ContainerCommand      string
	Desktop               bool
	LocalMachine          bool
	ComputerImage         string
	PublicURL             string
	AllowLocalConnections bool
	CloudComputers        bool
}

type Workspace struct {
	address     string
	httpServer  *http.Server
	toolsServer *http.Server
	auth        *auth.Service
	failed      chan error
	sessions    *session.Service
	fleet       *fleet.Service
	connections *connection.Service
	sharing     *sharing.Service
	agents      []*kiro.Pool
	releases    []func()
}

func PrepareHome(path string) (string, error) {
	home, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve home: %w", err)
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return "", fmt.Errorf("create home: %w", err)
	}
	return home, nil
}

func Start(settings Settings) (*Workspace, error) {
	workspace := &Workspace{failed: make(chan error, 1)}
	if err := workspace.start(settings); err != nil {
		workspace.releaseAll()
		return nil, err
	}
	return workspace, nil
}

func (workspace *Workspace) Address() string {
	return workspace.address
}

func (workspace *Workspace) Failed() <-chan error {
	return workspace.failed
}

func (workspace *Workspace) NewPairingCode(ctx context.Context) (string, error) {
	code, _, err := workspace.auth.NewPairingCode(ctx)
	return code, err
}

func (workspace *Workspace) HasSignIns(ctx context.Context) bool {
	return workspace.auth.HasSessions(ctx)
}

func (workspace *Workspace) RunningTurns() int {
	return workspace.sessions.RunningTurns()
}

func (workspace *Workspace) Stop(ctx context.Context) error {
	if workspace.sharing != nil {
		workspace.sharing.Close()
	}
	workspace.httpServer.Shutdown(ctx)
	workspace.toolsServer.Shutdown(ctx)
	workspace.sessions.Close()
	workspace.saveBotHomes()
	var closeErrors []error
	for _, agent := range workspace.agents {
		closeErrors = append(closeErrors, agent.Close(ctx))
	}
	workspace.connections.Close()
	workspace.fleet.Close()
	workspace.releaseAll()
	return errors.Join(closeErrors...)
}

func (workspace *Workspace) saveBotHomes() {
	ctx, cancel := context.WithTimeout(context.Background(), fleet.ShutdownSaveLimit)
	defer cancel()
	workspace.fleet.SaveDirtyBots(ctx)
}

func (workspace *Workspace) StopComputer(ctx context.Context) error {
	return workspace.fleet.StopLocal(ctx)
}

func (workspace *Workspace) start(settings Settings) error {
	home, err := PrepareHome(settings.Home)
	if err != nil {
		return err
	}
	claim, err := instance.Claim(home)
	if err != nil {
		return err
	}
	workspace.onRelease(func() { claim.Release() })
	listener, err := settings.Listen()
	if err != nil {
		return err
	}
	workspace.address = listener.Addr().String()
	workspace.onRelease(func() { listener.Close() })
	database, err := store.Open(filepath.Join(home, "miko.db"))
	if err != nil {
		return err
	}
	workspace.onRelease(func() { database.Close() })
	kiroLogs, err := os.OpenFile(filepath.Join(home, "kiro.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open kiro log: %w", err)
	}
	workspace.onRelease(func() { kiroLogs.Close() })
	toolsListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen for bot tools: %w", err)
	}
	workspace.onRelease(func() { toolsListener.Close() })
	handler, tools, err := workspace.assemble(settings, home, database, kiroLogs, "http://"+toolsListener.Addr().String()+"/mcp")
	if err != nil {
		return err
	}
	workspace.httpServer = &http.Server{Handler: handler}
	if workspace.sharing != nil {
		workspace.sharing.Serve(handler)
	}
	workspace.toolsServer = &http.Server{Handler: toolsOnly(tools)}
	go workspace.serve(workspace.httpServer, listener)
	go workspace.serve(workspace.toolsServer, toolsListener)
	return nil
}

func toolsOnly(tools http.Handler) http.Handler {
	routes := http.NewServeMux()
	routes.Handle("POST /mcp", tools)
	routes.Handle("GET /mcp", tools)
	return routes
}

func (workspace *Workspace) assemble(settings Settings, home string, database *store.Store, kiroLogs *os.File, toolsURL string) (http.Handler, http.Handler, error) {
	hub := server.NewHub()
	hub.SetAudience(access.NewAudience(database))
	members := member.NewService(member.Options{Store: database, Publisher: hub})
	notices, err := push.NewService(context.Background(), push.Options{Store: database, PublicURL: settings.PublicURL, Watching: hub.Watching, Deliver: hub.DeliverNotice})
	if err != nil {
		return nil, nil, err
	}
	hub.OnPublish(notices.OnPublished)
	containerCommand, localMachine := localMachineOf(settings, onPath)
	hosting := hostingRules(settings.Desktop, localMachine)
	var sessions *session.Service
	listener := func(event harness.Event) { sessions.HandleHarnessEvent(event) }
	var cloudSandboxes *kiro.CloudSandboxes
	computers := fleet.New(fleet.Options{
		Store:        database,
		Publisher:    hub,
		Home:         home,
		HostRoot:     filepath.Join(home, "bots"),
		LocalCommand: containerCommand,
		BuiltInName:  computerName(home),
		LocalOff:     !localMachine,
		ThisPC:       settings.Desktop,
		PCRoot:       pcRoot(),
		Image:        settings.ComputerImage,
		LocalImage:   settings.ComputerImage != "",
		PublicURL:    settings.PublicURL,
		Cloud:        cloudOf(settings, func() *kiro.CloudSandboxes { return cloudSandboxes }),
	})
	workspace.fleet = computers
	sealer := secret.ForHome(home)
	var secrets *vault.Service
	var bots *bot.Service
	var threads *thread.Service
	machines := func(ctx context.Context, agentSessionID string) (harness.Machine, error) {
		machine, err := secrets.Machines(computers.ForAgentSession)(ctx, agentSessionID)
		if err != nil {
			return nil, err
		}
		return bots.GuardPCCommands(ctx, agentSessionID, machine), nil
	}
	commands := background.NewService(background.Options{
		Wake: func(ctx context.Context, sessionID string, trigger string, text string) {
			sessions.ContinueLater(ctx, sessionID, trigger, text)
		},
		Changed: func(sessionID string) {
			sessions.PublishSession(context.Background(), sessionID)
			threads.PublishTaskOfSession(context.Background(), sessionID)
		},
	})
	moveToBackground := backgroundMover(database, commands)
	toolServerVisits := func(server harness.ToolServer) int {
		return bots.ToolServerVisits(server)
	}
	agentOptions := kiro.Options{Command: settings.KiroCommand, Directory: home, Logs: kiroLogs, Listener: listener, Machines: machines, Shells: computers.ShellForFolder, Background: moveToBackground, ToolServerVisits: toolServerVisits}
	botAgent, accounts := startAgents(home, database, sealer, agentOptions, kiroCloudOf(settings, computers, toolsURL))
	cloudSandboxes = kiro.NewCloudSandboxes(botAgent)
	workspace.agents = []*kiro.Pool{botAgent}
	endpoints := endpoint.NewService(endpoint.Options{Store: database, Sealer: sealer, Publisher: hub})
	mikoAgent := miko.New(miko.Options{Store: database, Endpoint: endpoints.Access, Machines: machines, Background: moveToBackground, Listener: listener})
	workspace.onRelease(func() { mikoAgent.Close(context.Background()) })
	servedTools := machinetools.NewServed(machinetools.ServedOptions{URL: toolsURL, Machines: machines, Background: moveToBackground})
	cliAgents, err := workspace.startCLIHarnesses(home, listener, servedTools)
	if err != nil {
		return nil, nil, err
	}
	sessions = session.NewService(session.Options{
		Store:      database,
		Harnesses:  append([]harness.Harness{mikoAgent, botAgent}, cliAgents.all()...),
		BotMachine: computers.ForBot,
		OnPC: func(ctx context.Context, botID string) bool {
			_, onPC := computers.PCHome(ctx, botID)
			return onPC
		},
		AttachmentsRoot: filepath.Join(home, "attachments"),
		PagesRoot:       filepath.Join(home, "pages"),
		Publisher:       hub,
		Background:      runningCommands(commands),
		CheckSpend:      members.CheckSpend,
		Charged: func(memberID string) {
			hub.PublishTo(memberID, api.Event{Type: api.EventUsageChanged})
		},
	})
	workspace.sessions = sessions
	secrets = vault.NewService(vault.Options{
		Store:     database,
		Sealer:    sealer,
		Publisher: hub,
		Cards: vault.Cards{
			Add:          sessions.AddSecretCard,
			Find:         sessions.SecretCard,
			Settle:       sessions.SettleSecretCard,
			RequireActor: sessions.RequireCardActor,
			IsGuestTurn:  sessions.IsGuestTurn,
		},
		Computers: vault.Computers{
			WriteFiles: computers.WriteSecretFiles,
			ClearFiles: computers.ClearSecretFiles,
			FillLogin:  computers.FillLogin,
		},
	})
	computers.SetSessions(sessions)
	routines := routine.NewService(routine.Options{Store: database, Sessions: sessions, Publisher: hub})
	updates := inbox.ForBotChats(database, sessions, inbox.DefaultDelay)
	worktrees := worktree.NewService(worktree.Options{
		Store: database,
		Home:  func(botID string) string { return bots.WorkingHome(botID) },
		Run: func(ctx context.Context, botID string, line string, windowsLine string) (string, error) {
			return bots.RunGitInHome(ctx, botID, line, windowsLine)
		},
	})
	threads = thread.NewService(thread.Options{
		Store:     database,
		Sessions:  sessions,
		Publisher: hub,
		Inbox:     updates,
		Worktrees: worktrees,
		TaskDone: func(ctx context.Context, task store.BotTask, finished store.Thread) {
			bots.ReviewTask(ctx, task, finished)
		},
	})
	connections := connection.NewService(connection.Options{
		Store:      database,
		Sessions:   sessions,
		Publisher:  hub,
		Sealer:     sealer,
		AllowLocal: settings.AllowLocalConnections,
		BotChanged: func(ctx context.Context, botID string, chatSessionID string) {
			bots.ConnectionsChanged(ctx, botID, chatSessionID)
		},
	})
	workspace.connections = connections
	watchers := watcher.NewService(watcher.Options{Store: database, Sessions: sessions, Publisher: hub, Call: connections.ReadForWatcher})
	sessions.SetTurnListener(func(ctx context.Context, finished session.FinishedTurn) {
		threads.OnTurnFinished(ctx, finished)
		bots.OnTurnFinished(ctx, finished)
		secrets.OnTurnFinished(ctx, finished)
		notices.OnTurnFinished(ctx, finished)
	})
	bots = bot.NewService(bot.Options{
		Store:       database,
		Sessions:    sessions,
		Publisher:   hub,
		Root:        filepath.Join(home, "bots"),
		ToolsURL:    toolsURL,
		Machine:     computers,
		Reach:       computers.Reach,
		MoveState:   computers.MoveState,
		Computers:   computers,
		Routines:    routines,
		Watchers:    watchers,
		Connections: connections,
		Vault:       secrets,
		Threads:     threads,
		Worktrees:   worktrees,
		Inbox:       updates,
		Background:  commands,
		Machines:    machines,
		CheckNewBot: members.CheckNewBot,
		Screen: bot.ScreenControl{
			Look:  computers.LookAtScreen,
			Act:   computers.ActOnScreen,
			Wake:  computers.WakeDesktop,
			Awake: computers.IsAwake,
		},
	})
	secrets.SetBotChanged(bots.PublishBot)
	members.SetRemover(func(ctx context.Context, memberID string) error {
		if err := removeMemberThings(ctx, memberID, bots, computers, connections); err != nil {
			return err
		}
		return secrets.RemoveAllOf(ctx, memberID)
	})
	computers.SetDesktopListener(func(botID string) { bots.ComputerChanged(context.Background(), botID) })
	computers.SetBotHooks(bots.IsBusy, func(ctx context.Context, botID string) { bots.PublishBot(ctx, botID) })
	computers.SetBotStopper(bots.StopWork)
	watchContext, stopWatching := context.WithCancel(context.Background())
	workspace.onRelease(stopWatching)
	sessions.SetHooks(bots)
	sessions.SetToolCallRunner(bots.RunApprovedToolCall)
	if err := sessions.RecoverInterruptedTurns(context.Background()); err != nil {
		return nil, nil, fmt.Errorf("recover interrupted turns: %w", err)
	}
	go routines.Run(watchContext)
	go watchers.Run(watchContext)
	go accounts.WatchUsage(watchContext)
	go endpoints.Run(watchContext)
	go botAgent.WatchIdle(watchContext)
	sharing := workspace.openSharing(settings, home, watchContext)
	go sessions.WatchTakeovers(watchContext)
	go sessions.WatchIdleBotChats(watchContext)
	go bots.WatchTasks(watchContext)
	go computers.WatchSaves(watchContext)
	computers.SetKeepAwake(sessions.BotsWithOpenTakeover)
	computers.RecoverRequests(context.Background())
	if err := computers.Open(context.Background()); err != nil {
		return nil, nil, err
	}
	workspace.auth = auth.NewService(auth.Options{Store: database})
	return server.New(server.Dependencies{
		ListenAddress: workspace.address,
		AllowedHosts:  allowedHosts(settings),
		Bots:          bots,
		Sections:      section.NewService(section.Options{Store: database, Publisher: hub}),
		Connections:   connections,
		Vault:         secrets,
		Fleet:         computers,
		Setup: setup.New(setup.Options{
			Agent:         accounts.Readiness(botAgent.Readiness),
			BuiltIn:       computers.CheckLocal,
			BuiltInOn:     computers.LocalOn(),
			ThisPC:        settings.Desktop,
			OtherMachines: computers.OtherMachines,
			Runtime:       containerCommand,
		}),
		Hosting:       hosting,
		Sharing:       sharing,
		SessionCookie: server.SessionCookieName(home),
		CLIStatuses:   cliAgents.statuses(),
		Usage:         usage.New(usage.Options{Agent: botAgent.Name(), Harness: botAgent.ID(), Read: botAgent.Usage, Accounts: accountsForUsage(accounts), Store: database}),
		Accounts:      accounts,
		Endpoints:     endpoints,
		Auth:          workspace.auth,
		Members:       members,
		Store:         database,
		Routines:      routines,
		Watchers:      watchers,
		Threads:       threads,
		Sessions:      sessions,
		Hub:           hub,
		Push:          notices,
		Screens:       screenTarget(bots, computers),
		UserInterface: web.Files(),
	}), mcp.NewServer("miko", toolResolver(bots.ResolveTools, servedTools.Resolve)), nil
}

func removeMemberThings(ctx context.Context, memberID string, bots *bot.Service, computers *fleet.Service, connections *connection.Service) error {
	if err := bots.ArchiveAllOf(ctx, memberID); err != nil {
		return fmt.Errorf("archive the member's bots: %w", err)
	}
	if err := computers.ArchiveAllOf(ctx, memberID); err != nil {
		return fmt.Errorf("archive the member's computers: %w", err)
	}
	if err := connections.RemoveAllOf(ctx, memberID); err != nil {
		return fmt.Errorf("remove the member's connections: %w", err)
	}
	return nil
}

func startAgents(home string, database *store.Store, sealer *secret.Sealer, agentOptions kiro.Options, cloudKiro *kiro.Cloud) (*kiro.Pool, *account.Service) {
	var accounts *account.Service
	pool := kiro.NewPool(kiro.PoolOptions{
		Agent:    agentOptions,
		Cloud:    cloudKiro,
		DataRoot: filepath.Join(home, "agent-accounts"),
		Accounts: kiro.Accounts{
			Place: func(ctx context.Context, owner string) (harness.Credential, error) { return accounts.Place(ctx, owner) },
			Find: func(ctx context.Context, accountID string) (harness.Credential, bool) {
				return accounts.Find(ctx, accountID)
			},
			Exhausted: func(ctx context.Context, accountID string) { accounts.MarkOutOfCredits(ctx, accountID) },
			Keep: func(ctx context.Context, accountID string) (harness.Credential, bool) {
				return accounts.Credential(ctx, accountID)
			},
		},
	})
	accounts = account.NewService(account.Options{
		Store:     database,
		Sealer:    sealer,
		CheckKey:  pool.CheckKey,
		ReadUsage: pool.AccountUsage,
		Forget:    pool.Forget,
	})
	return pool, accounts
}

func accountsForUsage(accounts *account.Service) func(ctx context.Context, fresh bool) []api.AgentAccount {
	return func(ctx context.Context, fresh bool) []api.AgentAccount {
		if fresh {
			accounts.Refresh(ctx)
		}
		listed, err := accounts.List(ctx)
		if err != nil {
			return nil
		}
		return listed
	}
}

func (workspace *Workspace) openSharing(settings Settings, home string, watchContext context.Context) *sharing.Service {
	if !settings.Desktop {
		return nil
	}
	_, port, err := net.SplitHostPort(workspace.address)
	if err != nil {
		return nil
	}
	workspace.sharing = sharing.Open(sharing.Options{Home: home, Port: port})
	go workspace.sharing.Watch(watchContext)
	return workspace.sharing
}

func (workspace *Workspace) serve(httpServer *http.Server, listener net.Listener) {
	err := httpServer.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return
	}
	select {
	case workspace.failed <- fmt.Errorf("serve http: %w", err):
	default:
	}
}

func (workspace *Workspace) onRelease(release func()) {
	workspace.releases = append(workspace.releases, release)
}

func (workspace *Workspace) releaseAll() {
	for index := len(workspace.releases) - 1; index >= 0; index-- {
		workspace.releases[index]()
	}
	workspace.releases = nil
}

func screenTarget(bots *bot.Service, computers *fleet.Service) server.ScreenFinder {
	return func(ctx context.Context, botID string) (server.ScreenTarget, error) {
		token, err := bots.ScreenToken(ctx, botID)
		if err != nil {
			return server.ScreenTarget{}, err
		}
		screen, err := computers.Screen(ctx, botID, token)
		if err != nil {
			return server.ScreenTarget{}, err
		}
		return server.ScreenTarget{URL: screen.URL, Dial: screen.Dial}, nil
	}
}

func computerName(home string) string {
	digest := sha256.Sum256([]byte(home))
	return "miko-computer-" + hex.EncodeToString(digest[:4])
}

func allowedHosts(settings Settings) []string {
	hosts := append([]string{}, settings.AllowedHosts...)
	if address, err := url.Parse(settings.PublicURL); err == nil && address.Hostname() != "" {
		hosts = append(hosts, address.Hostname())
	}
	return hosts
}
