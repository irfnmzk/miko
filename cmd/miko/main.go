package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/bot"
	"github.com/irfnmzk/miko/internal/computer"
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

type configuration struct {
	home             string
	listen           string
	allowHosts       string
	kiroCommand      string
	containerCommand string
}

func main() {
	if err := run(readConfiguration()); err != nil {
		log.Fatal(err)
	}
}

func readConfiguration() configuration {
	var settings configuration
	flag.StringVar(&settings.home, "home", defaultHome(), "folder where miko keeps its state")
	flag.StringVar(&settings.listen, "listen", "127.0.0.1:7420", "address the web interface listens on")
	flag.StringVar(&settings.allowHosts, "allow-host", "", "extra host names the web interface answers, comma separated, such as the name tailscale serve gives this machine")
	flag.StringVar(&settings.kiroCommand, "kiro", "kiro-cli", "kiro-cli executable")
	flag.StringVar(&settings.containerCommand, "container", "docker", "container command that runs the bots' computer (docker or podman)")
	flag.Parse()
	return settings
}

func defaultHome() string {
	if home := os.Getenv("MIKO_HOME"); home != "" {
		return home
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return ".miko"
	}
	return filepath.Join(userHome, ".miko")
}

func run(settings configuration) error {
	home, err := filepath.Abs(settings.home)
	if err != nil {
		return fmt.Errorf("resolve home: %w", err)
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return fmt.Errorf("create home: %w", err)
	}
	claim, err := instance.Claim(home)
	if err != nil {
		return err
	}
	defer claim.Release()
	database, err := store.Open(filepath.Join(home, "miko.db"))
	if err != nil {
		return err
	}
	defer database.Close()
	kiroLogs, err := os.OpenFile(filepath.Join(home, "kiro.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open kiro log: %w", err)
	}
	defer kiroLogs.Close()

	hub := server.NewHub()
	var sessions *session.Service
	agent := kiro.New(kiro.Options{
		Command:   settings.kiroCommand,
		Directory: home,
		Logs:      kiroLogs,
		Listener:  func(event harness.Event) { sessions.HandleHarnessEvent(event) },
	})
	botComputer := computer.New(computer.Options{
		Command:  settings.containerCommand,
		Name:     computerName(home),
		Volume:   computerName(home) + "-home",
		Network:  computerName(home) + "-network",
		HostRoot: filepath.Join(home, "bots"),
	})
	botAgent := kiro.New(kiro.Options{
		Command:   settings.kiroCommand,
		Directory: home,
		Logs:      kiroLogs,
		Listener:  func(event harness.Event) { sessions.HandleHarnessEvent(event) },
		Machine:   botComputer,
	})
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
	routines := routine.NewService(routine.Options{Store: database, Sessions: sessions, Publisher: hub})
	bots := bot.NewService(bot.Options{
		Store:     database,
		Sessions:  sessions,
		Publisher: hub,
		Root:      filepath.Join(home, "bots"),
		ToolsURL:  "http://" + loopbackAddress(settings.listen) + "/mcp",
		Machine:   botComputer,
		Routines:  routines,
		Screen: bot.ScreenControl{
			Look:  botComputer.LookAtScreen,
			Act:   botComputer.ActOnScreen,
			Wake:  wakeDesktop(botComputer),
			Awake: botComputer.IsAwake,
		},
	})
	botComputer.SetDesktopListener(func(botID string) { bots.ComputerChanged(context.Background(), botID) })
	watchContext, stopWatching := context.WithCancel(context.Background())
	defer stopWatching()
	go botComputer.WatchDesktops(watchContext)
	sessions.SetHooks(bots)
	if err := sessions.RecoverInterruptedTurns(context.Background()); err != nil {
		return fmt.Errorf("recover interrupted turns: %w", err)
	}
	go routines.Run(watchContext)
	go sessions.WatchTakeovers(watchContext)
	botComputer.SetKeepAwake(sessions.BotsWithOpenTakeover)
	userHome, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find user home: %w", err)
	}
	projects := project.NewService(project.Options{Store: database, Publisher: hub, Home: userHome})

	terminals := terminal.NewManager(func(info terminal.Info, removed bool) {
		changed := server.ToAPITerminal(info)
		if removed {
			hub.Publish(api.Event{Type: api.EventTerminalRemoved, SessionID: info.SessionID, Terminal: &changed})
			return
		}
		hub.Publish(api.Event{Type: api.EventTerminalChanged, SessionID: info.SessionID, Terminal: &changed})
	})

	httpServer := &http.Server{Addr: settings.listen, Handler: server.New(server.Dependencies{
		ListenAddress: settings.listen,
		AllowedHosts:  strings.Split(settings.allowHosts, ","),
		Bots:          bots,
		Routines:      routines,
		Tools:         mcp.NewServer("miko", bots.ResolveTools),
		Sessions:      sessions,
		Terminals:     terminals,
		Projects:      projects,
		Hub:           hub,
		Screens: func(ctx context.Context, botID string) (string, error) {
			token, err := bots.ScreenToken(ctx, botID)
			if err != nil {
				return "", err
			}
			return botComputer.ScreenURL(ctx, botID, token)
		},
		UserInterface: web.Files(),
	})}
	stopped := make(chan error, 1)
	go func() { stopped <- httpServer.ListenAndServe() }()
	log.Printf("miko is running at http://%s (home %s)", settings.listen, home)

	interrupted, stopListening := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopListening()
	select {
	case err := <-stopped:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http: %w", err)
		}
	case <-interrupted.Done():
	}
	return shutDown(httpServer, sessions, terminals, botComputer, agent, botAgent)
}

func shutDown(httpServer *http.Server, sessions *session.Service, terminals *terminal.Manager, botComputer *computer.Computer, agents ...*kiro.Kiro) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	httpServer.Shutdown(ctx)
	terminals.CloseAll()
	sessions.Close()
	var closeErrors []error
	for _, each := range agents {
		closeErrors = append(closeErrors, each.Close(ctx))
	}
	botComputer.Close()
	return errors.Join(closeErrors...)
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
