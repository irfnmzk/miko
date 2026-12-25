package cloud

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
)

const (
	containerName  = "miko-kiro"
	containerHome  = "/home/miko"
	containerSetup = 10 * time.Minute
	installKiro    = `test -x "$HOME/.local/bin/kiro-cli" || curl -fsSL https://cli.kiro.dev/install | bash`
	runKiro        = `IFS= read -r KIRO_API_KEY; export KIRO_API_KEY XDG_DATA_HOME="$HOME/accounts/$1"; mkdir -p "$XDG_DATA_HOME"; exec "$HOME/.local/bin/kiro-cli" acp --agent-engine v3 2>>/tmp/kiro.log`
	makeFolder     = `mkdir -p "$1" && chown miko: "$1"`
)

type Docker struct {
	Run   func(ctx context.Context, input io.Reader, arguments ...string) ([]byte, error)
	Open  func(ctx context.Context, arguments ...string) (*computer.Pipe, error)
	Close func()
}

type Launch struct {
	Image     string
	AccountID string
	Key       string
	ToolsURL  string
}

type Running struct {
	Pipe     *computer.Pipe
	ToolsURL string
	docker   Docker
	relay    *computer.Pipe
	once     sync.Once
}

func Start(ctx context.Context, docker Docker, launch Launch) (*Running, error) {
	running := &Running{docker: docker}
	if err := running.start(ctx, launch); err != nil {
		running.Close()
		return nil, err
	}
	return running, nil
}

func (running *Running) start(ctx context.Context, launch Launch) error {
	setupContext, cancel := context.WithTimeout(ctx, containerSetup)
	defer cancel()
	if err := running.ensureContainer(setupContext, launch.Image); err != nil {
		return err
	}
	if _, err := running.docker.Run(setupContext, nil, "exec", containerName, "bash", "-c", installKiro); err != nil {
		return fmt.Errorf("install kiro in the sandbox: %w", err)
	}
	relayEnded := make(chan struct{})
	if err := running.openRelay(ctx, launch.ToolsURL, relayEnded); err != nil {
		return err
	}
	pipe, err := running.docker.Open(ctx, "exec", "--interactive", containerName, "bash", "-c", runKiro, "kiro", launch.AccountID)
	if err != nil {
		return fmt.Errorf("start kiro in the sandbox: %w", err)
	}
	running.Pipe = pipe
	go func() {
		<-relayEnded
		pipe.Close()
	}()
	if _, err := pipe.Input.Write([]byte(launch.Key + "\n")); err != nil {
		return fmt.Errorf("sign kiro in: %w", err)
	}
	return nil
}

func (running *Running) ensureContainer(ctx context.Context, image string) error {
	state, err := running.docker.Run(ctx, nil, "container", "inspect", "--format", "{{.State.Running}} {{.Config.Image}}", containerName)
	fields := strings.Fields(string(state))
	exists := err == nil && len(fields) == 2
	if exists && fields[0] == "true" && fields[1] == image {
		return nil
	}
	if exists {
		if _, err := running.docker.Run(ctx, nil, "rm", "--force", containerName); err != nil {
			return fmt.Errorf("replace kiro's container: %w", err)
		}
	}
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "no such") {
		return fmt.Errorf("find kiro's container: %w", err)
	}
	_, err = running.docker.Run(ctx, nil, "run", "--detach", "--init", "--restart", "unless-stopped", "--name", containerName,
		"--volume", containerName+"-home:"+containerHome, image, "sleep", "infinity")
	if err != nil {
		return fmt.Errorf("start kiro's container: %w", err)
	}
	return nil
}

func (running *Running) openRelay(ctx context.Context, toolsURL string, ended chan<- struct{}) error {
	parsed, err := url.Parse(toolsURL)
	if err != nil {
		return fmt.Errorf("read the tools address: %w", err)
	}
	pipe, err := running.docker.Open(ctx, "exec", "--interactive", containerName, "python3", "-c", relayScript)
	if err != nil {
		return fmt.Errorf("start the tools relay: %w", err)
	}
	running.relay = pipe
	port, err := startRelay(pipe, parsed.Host, ended)
	if err != nil {
		return err
	}
	parsed.Host = fmt.Sprintf("127.0.0.1:%d", port)
	running.ToolsURL = parsed.String()
	return nil
}

func (running *Running) MakeFolder(ctx context.Context, folder string) error {
	if _, err := running.docker.Run(ctx, nil, "exec", "--user", "root", containerName, "bash", "-c", makeFolder, "folder", folder); err != nil {
		return fmt.Errorf("make the chat's folder in the sandbox: %w", err)
	}
	return nil
}

func (running *Running) Close() {
	running.once.Do(func() {
		if running.Pipe != nil {
			running.Pipe.Close()
		}
		if running.relay != nil {
			running.relay.Close()
		}
		running.docker.Close()
	})
}
