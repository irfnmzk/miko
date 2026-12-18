package computer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var botIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type Desktop struct {
	Display   int
	DebugPort int
}

type gatewayAddress struct {
	mutex   sync.Mutex
	address string
}

func (computer *Computer) Desktop(ctx context.Context, botID string, token string) (Desktop, error) {
	if computer.options.PC {
		return Desktop{}, ErrNotOnPC
	}
	if !botIDPattern.MatchString(botID) || !botIDPattern.MatchString(token) {
		return Desktop{}, errors.New("invalid bot or screen token")
	}
	if err := computer.Ensure(ctx); err != nil {
		return Desktop{}, err
	}
	computer.markUsed()
	output, err := computer.inside(ctx, nil, execution{}, "miko-desktop", "ensure", botID, token)
	if err != nil {
		computer.forgetIfStopped(err)
		return Desktop{}, fmt.Errorf("start desktop: %w", err)
	}
	desktop, err := parseDesktop(string(output))
	if err != nil {
		return Desktop{}, err
	}
	computer.markAwake(botID)
	return desktop, nil
}

func parseDesktop(output string) (Desktop, error) {
	fields := strings.Fields(output)
	if len(fields) != 2 {
		return Desktop{}, fmt.Errorf("unexpected desktop answer %q", output)
	}
	display, displayErr := strconv.Atoi(fields[0])
	debugPort, portErr := strconv.Atoi(fields[1])
	if displayErr != nil || portErr != nil {
		return Desktop{}, fmt.Errorf("unexpected desktop answer %q", output)
	}
	return Desktop{Display: display, DebugPort: debugPort}, nil
}

func (computer *Computer) ScreenURL(ctx context.Context, botID string, token string) (string, error) {
	if computer.options.PC {
		return "", ErrNotOnPC
	}
	if err := computer.Attach(ctx, botID, token); err != nil {
		return "", err
	}
	address, err := computer.gatewayAddress(ctx)
	if err != nil {
		return "", err
	}
	return "ws://" + address + "/websockify?token=" + token, nil
}

func (computer *Computer) DialScreen(ctx context.Context, address string) (net.Conn, error) {
	if computer.options.PC {
		return nil, ErrNotOnPC
	}
	return computer.runner.dial(ctx, address)
}

func (computer *Computer) gatewayAddress(ctx context.Context) (string, error) {
	computer.gateway.mutex.Lock()
	defer computer.gateway.mutex.Unlock()
	if computer.gateway.address != "" {
		return computer.gateway.address, nil
	}
	if computer.options.Standalone {
		computer.gateway.address = "127.0.0.1:" + gatewayPort
		return computer.gateway.address, nil
	}
	output, err := computer.docker(ctx, nil, "port", computer.options.Name, gatewayPort+"/tcp")
	if err != nil {
		return "", fmt.Errorf("find screen gateway: %w", err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if strings.HasPrefix(line, "127.0.0.1:") {
			computer.gateway.address = strings.TrimSpace(line)
			return computer.gateway.address, nil
		}
	}
	return "", fmt.Errorf("screen gateway is not published on 127.0.0.1: %q", output)
}

func (computer *Computer) forgetGateway() {
	computer.gateway.mutex.Lock()
	defer computer.gateway.mutex.Unlock()
	computer.gateway.address = ""
}
