package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/bot"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/group"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/kiro"
	"github.com/irfnmzk/miko/internal/instance"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/project"
	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/server"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/terminal"
	"github.com/irfnmzk/miko/web"
)

type Settings struct {
	Home             string
	Listen           func() (net.Listener, error)
	AllowedHosts     []string
	KiroCommand      string
	ContainerCommand string
}

type Workspace struct {
	address    string
	httpServer *http.Server
	failed     chan error
	sessions   *session.Service
	terminals  *terminal.Manager
	computer   *computer.Computer
	agents     []*kiro.Kiro
	releases   []func()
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

func (workspace *Workspace) RunningTurns() int {
	return workspace.sessions.RunningTurns()
}

func (workspace *Workspace) Stop(ctx context.Context) error {
	workspace.httpServer.Shutdown(ctx)
	workspace.terminals.CloseAll()
	workspace.sessions.Close()
	var closeErrors []error
	for _, agent := range workspace.agents {
		closeErrors = append(closeErrors, agent.Close(ctx))
	}
	workspace.computer.Close()
	workspace.releaseAll()
	return errors.Join(closeErrors...)
}

func (workspace *Workspace) StopComputer(ctx context.Context) error {
	return workspace.computer.Stop(ctx)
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
	handler, err := workspace.assemble(settings, home, database, kiroLogs)
	if err != nil {
		return err
	}
	workspace.httpServer = &http.Server{Handler: handler}
	go workspace.serve(listener)
	return nil
}

func (workspace *Workspace) assemble(settings Settings, home string, database *store.Store, kiroLogs *os.File) (http.Handler, error) {
	hub := server.NewHub()
	var sessions *session.Service
	listener := func(event harness.Event) { sessions.HandleHarnessEvent(event) }
	agent := kiro.New(kiro.Options{Command: settings.KiroCommand, Directory: home, Logs: kiroLogs, Listener: listener})
	botComputer := computer.New(computer.Options{
		Command:  settings.ContainerCommand,
		Name:     computerName(home),
		Volume:   computerName(home) + "-home",
		Network:  computerName(home) + "-network",
		HostRoot: filepath.Join(home, "bots"),
	})
	botAgent := kiro.New(kiro.Options{Command: settings.KiroCommand, Directory: home, Logs: kiroLogs, Listener: listener, Machine: botComputer})
	workspace.agents = []*kiro.Kiro{agent, botAgent}
	workspace.computer = botComputer
	sessions = session.NewService(session.Options{
		Store:           database,
		Harnesses:       []harness.Harness{agent},
		BotHarness:      botAgent,
		BotMachine:      botComputer,
		AttachmentsRoot: filepath.Join(home, "attachments"),
		Publisher:       hub,
		ScratchRoot:     filepath.Join(home, "scratch"),
		WorktreesRoot:   filepath.Join(home, "worktrees"),
	})
	workspace.sessions = sessions
	routines := routine.NewService(routine.Options{Store: database, Sessions: sessions, Publisher: hub})
	var bots *bot.Service
	groups := group.NewService(group.Options{
		Store:      database,
		Sessions:   sessions,
		Publisher:  hub,
		Root:       filepath.Join(home, "groups"),
		BotChanged: func(ctx context.Context, sessionID string) { bots.PublishBotOfSession(ctx, sessionID) },
	})
	sessions.SetTurnListener(groups.OnTurnFinished)
	bots = bot.NewService(bot.Options{
		Store:     database,
		Sessions:  sessions,
		Publisher: hub,
		Root:      filepath.Join(home, "bots"),
		ToolsURL:  "http://" + loopbackAddress(workspace.address) + "/mcp",
		Machine:   botComputer,
		Routines:  routines,
		Groups:    groups,
		Screen: bot.ScreenControl{
			Look:  botComputer.LookAtScreen,
			Act:   botComputer.ActOnScreen,
			Wake:  wakeDesktop(botComputer),
			Awake: botComputer.IsAwake,
		},
	})
	botComputer.SetDesktopListener(func(botID string) { bots.ComputerChanged(context.Background(), botID) })
	watchContext, stopWatching := context.WithCancel(context.Background())
	workspace.onRelease(stopWatching)
	go botComputer.WatchDesktops(watchContext)
	sessions.SetHooks(bots)
	if err := sessions.RecoverInterruptedTurns(context.Background()); err != nil {
		return nil, fmt.Errorf("recover interrupted turns: %w", err)
	}
	go routines.Run(watchContext)
	go sessions.WatchTakeovers(watchContext)
	go sessions.WatchIdleBotChats(watchContext)
	go bots.WatchTasks(watchContext)
	botComputer.SetKeepAwake(sessions.BotsWithOpenTakeover)
	userHome, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find user home: %w", err)
	}
	workspace.terminals = terminal.NewManager(terminalPublisher(hub))
	return server.New(server.Dependencies{
		ListenAddress: workspace.address,
		AllowedHosts:  settings.AllowedHosts,
		Bots:          bots,
		Groups:        groups,
		Routines:      routines,
		Tools:         mcp.NewServer("miko", bots.ResolveTools),
		Sessions:      sessions,
		Terminals:     workspace.terminals,
		Projects:      project.NewService(project.Options{Store: database, Publisher: hub, Home: userHome}),
		Hub:           hub,
		Screens:       screenAddress(bots, botComputer),
		UserInterface: web.Files(),
	}), nil
}

func (workspace *Workspace) serve(listener net.Listener) {
	err := workspace.httpServer.Serve(listener)
	if !errors.Is(err, http.ErrServerClosed) {
		workspace.failed <- fmt.Errorf("serve http: %w", err)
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

func terminalPublisher(hub *server.Hub) func(info terminal.Info, removed bool) {
	return func(info terminal.Info, removed bool) {
		changed := server.ToAPITerminal(info)
		if removed {
			hub.Publish(api.Event{Type: api.EventTerminalRemoved, SessionID: info.SessionID, Terminal: &changed})
			return
		}
		hub.Publish(api.Event{Type: api.EventTerminalChanged, SessionID: info.SessionID, Terminal: &changed})
	}
}

func screenAddress(bots *bot.Service, botComputer *computer.Computer) func(ctx context.Context, botID string) (string, error) {
	return func(ctx context.Context, botID string) (string, error) {
		token, err := bots.ScreenToken(ctx, botID)
		if err != nil {
			return "", err
		}
		return botComputer.ScreenURL(ctx, botID, token)
	}
}

func wakeDesktop(botComputer *computer.Computer) func(ctx context.Context, botID string, token string) error {
	return func(ctx context.Context, botID string, token string) error {
		_, err := botComputer.Desktop(ctx, botID, token)
		return err
	}
}

func computerName(home string) string {
	digest := sha256.Sum256([]byte(home))
	return "miko-computer-" + hex.EncodeToString(digest[:4])
}

func loopbackAddress(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return listen
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}
