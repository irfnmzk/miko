package agent

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"sync"

	"golang.org/x/crypto/ssh"
)

type execRequest struct {
	Command string
}

type exitStatus struct {
	Status uint32
}

const commandNotFoundExitCode = 127

type session struct {
	channel ssh.Channel
	mutex   sync.Mutex
	command *exec.Cmd
}

func serveSession(ctx context.Context, newChannel ssh.NewChannel) {
	channel, requests, err := newChannel.Accept()
	if err != nil {
		return
	}
	defer channel.Close()
	running := &session{channel: channel}
	finished := make(chan struct{})
	for {
		select {
		case request, open := <-requests:
			if !open {
				running.kill()
				return
			}
			running.answer(ctx, request, finished)
		case <-finished:
			go ssh.DiscardRequests(requests)
			return
		case <-ctx.Done():
			running.kill()
			return
		}
	}
}

func (running *session) answer(ctx context.Context, request *ssh.Request, finished chan struct{}) {
	switch request.Type {
	case "exec":
		request.Reply(running.start(ctx, request.Payload, finished), nil)
	case "signal":
		running.kill()
		replyIfAsked(request, true)
	default:
		replyIfAsked(request, false)
	}
}

func replyIfAsked(request *ssh.Request, ok bool) {
	if request.WantReply {
		request.Reply(ok, nil)
	}
}

func (running *session) start(ctx context.Context, payload []byte, finished chan struct{}) bool {
	running.mutex.Lock()
	defer running.mutex.Unlock()
	if running.command != nil {
		return false
	}
	var request execRequest
	if err := ssh.Unmarshal(payload, &request); err != nil {
		return false
	}
	words, err := parseCommandLine(request.Command)
	if err != nil {
		running.channel.Stderr().Write([]byte(err.Error() + "\n"))
		return false
	}
	command := exec.CommandContext(ctx, words[0], words[1:]...)
	prepareProcessGroup(command)
	command.Cancel = func() error {
		killProcessGroup(command)
		return nil
	}
	input, err := command.StdinPipe()
	if err != nil {
		return false
	}
	command.Stdout = running.channel
	command.Stderr = running.channel.Stderr()
	command.WaitDelay = leftoverOutputWait
	if err := command.Start(); err != nil {
		running.channel.Stderr().Write([]byte(err.Error() + "\n"))
		go running.finish(commandNotFoundExitCode, finished)
		return true
	}
	running.command = command
	go func() {
		io.Copy(input, running.channel)
		input.Close()
	}()
	go running.wait(command, finished)
	return true
}

func (running *session) wait(command *exec.Cmd, finished chan struct{}) {
	running.finish(exitCodeOf(withoutLeftoverOutput(command.Wait())), finished)
}

func (running *session) finish(status uint32, finished chan struct{}) {
	running.channel.SendRequest("exit-status", false, ssh.Marshal(exitStatus{Status: status}))
	running.channel.Close()
	close(finished)
}

func (running *session) kill() {
	running.mutex.Lock()
	defer running.mutex.Unlock()
	if running.command != nil {
		killProcessGroup(running.command)
	}
}

func withoutLeftoverOutput(err error) error {
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	return err
}

func exitCodeOf(err error) uint32 {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() >= 0 {
		return uint32(exitError.ExitCode())
	}
	return 255
}
