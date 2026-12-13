package terminal

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/charmbracelet/x/xpty"
)

const (
	scrollbackBytes   = 512 << 10
	subscriberBacklog = 256
	readChunkBytes    = 32 << 10
)

var ErrNotFound = errors.New("terminal not found")

type Info struct {
	ID        string
	SessionID string
	Title     string
	Running   bool
	ExitCode  int
	CreatedAt time.Time
}

type Terminal struct {
	mutex       sync.Mutex
	info        Info
	pty         xpty.Pty
	command     *exec.Cmd
	scrollback  []byte
	subscribers map[chan []byte]bool
	exited      chan struct{}
}

func start(id string, sessionID string, cwd string, shell []string, columns int, rows int) (*Terminal, error) {
	pty, err := xpty.NewPty(columns, rows)
	if err != nil {
		return nil, err
	}
	command := exec.Command(shell[0], shell[1:]...)
	command.Dir = cwd
	command.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	prepareSession(command)
	if err := pty.Start(command); err != nil {
		pty.Close()
		return nil, err
	}
	terminal := &Terminal{
		info:        Info{ID: id, SessionID: sessionID, Title: shellName(shell[0]), Running: true, CreatedAt: time.Now()},
		pty:         pty,
		command:     command,
		subscribers: map[chan []byte]bool{},
		exited:      make(chan struct{}),
	}
	go terminal.pump()
	go terminal.wait()
	return terminal, nil
}

func (terminal *Terminal) Info() Info {
	terminal.mutex.Lock()
	defer terminal.mutex.Unlock()
	return terminal.info
}

func (terminal *Terminal) Write(input []byte) error {
	_, err := terminal.pty.Write(input)
	return err
}

func (terminal *Terminal) Resize(columns int, rows int) error {
	if columns <= 0 || rows <= 0 {
		return nil
	}
	return terminal.pty.Resize(columns, rows)
}

func (terminal *Terminal) Attach() (scrollback []byte, output <-chan []byte, detach func()) {
	terminal.mutex.Lock()
	defer terminal.mutex.Unlock()
	channel := make(chan []byte, subscriberBacklog)
	if terminal.info.Running {
		terminal.subscribers[channel] = true
	} else {
		close(channel)
	}
	detach = func() {
		terminal.mutex.Lock()
		defer terminal.mutex.Unlock()
		if terminal.subscribers[channel] {
			delete(terminal.subscribers, channel)
			close(channel)
		}
	}
	return append([]byte(nil), terminal.scrollback...), channel, detach
}

func (terminal *Terminal) Exited() <-chan struct{} {
	return terminal.exited
}

func (terminal *Terminal) pump() {
	buffer := make([]byte, readChunkBytes)
	for {
		count, err := terminal.pty.Read(buffer)
		if count > 0 {
			terminal.broadcast(append([]byte(nil), buffer[:count]...))
		}
		if err != nil {
			return
		}
	}
}

func (terminal *Terminal) broadcast(chunk []byte) {
	terminal.mutex.Lock()
	defer terminal.mutex.Unlock()
	terminal.scrollback = append(terminal.scrollback, chunk...)
	if overflow := len(terminal.scrollback) - scrollbackBytes; overflow > 0 {
		terminal.scrollback = append([]byte(nil), terminal.scrollback[overflow:]...)
	}
	for channel := range terminal.subscribers {
		select {
		case channel <- chunk:
		default:
			delete(terminal.subscribers, channel)
			close(channel)
		}
	}
}

func (terminal *Terminal) wait() {
	err := xpty.WaitProcess(context.Background(), terminal.command)
	exitCode := 0
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		exitCode = exitError.ExitCode()
	}
	time.Sleep(50 * time.Millisecond)
	terminal.pty.Close()
	terminal.mutex.Lock()
	terminal.info.Running = false
	terminal.info.ExitCode = exitCode
	for channel := range terminal.subscribers {
		delete(terminal.subscribers, channel)
		close(channel)
	}
	terminal.mutex.Unlock()
	close(terminal.exited)
}

func (terminal *Terminal) stop() {
	hangUp(terminal.command)
	select {
	case <-terminal.exited:
	case <-time.After(time.Second):
	}
	killSession(terminal.command)
	select {
	case <-terminal.exited:
	case <-time.After(3 * time.Second):
		terminal.pty.Close()
	}
}
