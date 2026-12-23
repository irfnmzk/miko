package tailnet

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/processtree"
)

const readLimit = 5 * time.Second

type State string

const (
	Missing    State = "missing"
	Stopped    State = "stopped"
	NoMagicDNS State = "no-magic-dns"
	Ready      State = "ready"
)

type Node struct {
	State State
	IPv4  string
	Name  string
}

var fallbackCommands = []string{
	"/Applications/Tailscale.app/Contents/MacOS/Tailscale",
	`C:\Program Files\Tailscale\tailscale.exe`,
}

func Read(ctx context.Context) Node {
	command, found := findCommand(exec.LookPath)
	if !found {
		return Node{State: Missing}
	}
	output, err := runStatus(ctx, command)
	if err != nil {
		return Node{State: Stopped}
	}
	return nodeOf(output)
}

func findCommand(lookPath func(string) (string, error)) (string, bool) {
	if path, err := lookPath("tailscale"); err == nil {
		return path, true
	}
	for _, candidate := range fallbackCommands {
		if path, err := lookPath(candidate); err == nil {
			return path, true
		}
	}
	return "", false
}

func runStatus(ctx context.Context, program string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, readLimit)
	defer cancel()
	command := exec.CommandContext(ctx, program, "status", "--json")
	processtree.Prepare(command)
	command.Cancel = func() error {
		processtree.Kill(command)
		return nil
	}
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("read tailscale status: %w", err)
	}
	return output, nil
}

type statusOutput struct {
	BackendState   string
	CurrentTailnet *struct {
		MagicDNSEnabled bool
	}
	Self *struct {
		DNSName      string
		TailscaleIPs []string
	}
}

func nodeOf(output []byte) Node {
	var status statusOutput
	if err := json.Unmarshal(output, &status); err != nil || status.BackendState != "Running" || status.Self == nil {
		return Node{State: Stopped}
	}
	ipv4 := firstIPv4(status.Self.TailscaleIPs)
	if ipv4 == "" {
		return Node{State: Stopped}
	}
	name := strings.TrimSuffix(status.Self.DNSName, ".")
	if status.CurrentTailnet == nil || !status.CurrentTailnet.MagicDNSEnabled || name == "" {
		return Node{State: NoMagicDNS, IPv4: ipv4}
	}
	return Node{State: Ready, IPv4: ipv4, Name: strings.ToLower(name)}
}

func firstIPv4(addresses []string) string {
	for _, address := range addresses {
		if ip := net.ParseIP(address); ip != nil && ip.To4() != nil {
			return ip.String()
		}
	}
	return ""
}
