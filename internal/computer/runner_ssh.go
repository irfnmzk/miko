package computer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/irfnmzk/miko/internal/problem"
)

const (
	sshDialTimeout = 10 * time.Second
	sshRetryAfter  = 10 * time.Second
	sshKeepAlive   = 30 * time.Second
)

var errRunnerClosed = errors.New("this computer was closed")

type SSHTarget struct {
	Host           string
	Port           int
	User           string
	HostKey        string
	Signer         ssh.Signer
	Dial           func(ctx context.Context) (net.Conn, error)
	Timeout        time.Duration
	CurrentHostKey func(ctx context.Context) (string, error)
}

func (target SSHTarget) dialTimeout() time.Duration {
	if target.Timeout > 0 {
		return target.Timeout
	}
	return sshDialTimeout
}

func (target SSHTarget) address() string {
	return net.JoinHostPort(target.Host, strconv.Itoa(target.Port))
}

func (target SSHTarget) savedHostKey(ctx context.Context) (string, error) {
	if target.CurrentHostKey != nil {
		return target.CurrentHostKey(ctx)
	}
	return target.HostKey, nil
}

type sshRunner struct {
	target   SSHTarget
	command  string
	leading  []string
	mutex    sync.Mutex
	client   *ssh.Client
	failedAt time.Time
	failure  error
	closed   bool
}

func newSSHRunner(target SSHTarget, command string, leading ...string) *sshRunner {
	return &sshRunner{target: target, command: command, leading: leading}
}

func (remote *sshRunner) run(ctx context.Context, input io.Reader, output io.Writer, arguments []string) (string, error) {
	session, err := remote.session(ctx)
	if err != nil {
		return "", err
	}
	defer session.Close()
	errorOutput := &lockedBuffer{}
	session.Stdin = input
	session.Stdout = output
	session.Stderr = errorOutput
	finished := make(chan error, 1)
	go func() { finished <- session.Run(remote.commandLine(arguments)) }()
	select {
	case err := <-finished:
		return errorOutput.String(), err
	case <-ctx.Done():
		session.Signal(ssh.SIGKILL)
		session.Close()
		<-finished
		return errorOutput.String(), ctx.Err()
	}
}

type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (locked *lockedBuffer) Write(data []byte) (int, error) {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()
	return locked.buffer.Write(data)
}

func (locked *lockedBuffer) String() string {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()
	return locked.buffer.String()
}

func (remote *sshRunner) start(ctx context.Context, input io.Reader, arguments []string, output io.Writer, onCancel func()) (func() error, error) {
	session, err := remote.session(ctx)
	if err != nil {
		return nil, err
	}
	session.Stdin = input
	session.Stdout = output
	session.Stderr = output
	if err := session.Start(remote.commandLine(arguments)); err != nil {
		session.Close()
		return nil, err
	}
	finished := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			onCancel()
			session.Signal(ssh.SIGKILL)
			session.Close()
		case <-finished:
		}
	}()
	wait := func() error {
		defer close(finished)
		defer session.Close()
		return session.Wait()
	}
	return wait, nil
}

func (remote *sshRunner) dial(ctx context.Context, address string) (net.Conn, error) {
	client, err := remote.connect(ctx)
	if err != nil {
		return nil, err
	}
	return client.DialContext(ctx, "tcp", address)
}

func (remote *sshRunner) installed() bool {
	return true
}

func (remote *sshRunner) close() {
	remote.mutex.Lock()
	defer remote.mutex.Unlock()
	remote.closed = true
	if remote.client != nil {
		remote.client.Close()
		remote.client = nil
	}
}

func (remote *sshRunner) commandLine(arguments []string) string {
	quoted := []string{}
	if remote.command != "" {
		quoted = append(quoted, shellQuote(remote.command))
	}
	for _, argument := range append(append([]string{}, remote.leading...), arguments...) {
		quoted = append(quoted, shellQuote(argument))
	}
	return strings.Join(quoted, " ")
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func (remote *sshRunner) session(ctx context.Context) (*ssh.Session, error) {
	client, err := remote.connect(ctx)
	if err != nil {
		return nil, err
	}
	session, err := client.NewSession()
	if err == nil {
		return session, nil
	}
	remote.forget(client)
	client, err = remote.connect(ctx)
	if err != nil {
		return nil, err
	}
	session, err = client.NewSession()
	if err != nil {
		remote.forget(client)
		return nil, remote.offline(err)
	}
	return session, nil
}

func (remote *sshRunner) connect(ctx context.Context) (*ssh.Client, error) {
	remote.mutex.Lock()
	defer remote.mutex.Unlock()
	if remote.closed {
		return nil, errRunnerClosed
	}
	if remote.client != nil {
		return remote.client, nil
	}
	if !remote.failedAt.IsZero() && time.Since(remote.failedAt) < sshRetryAfter {
		return nil, remote.failure
	}
	client, err := DialSSH(ctx, remote.target)
	if err != nil {
		log.Printf("ssh to %s: %v", remote.target.Host, err)
		remote.failedAt = time.Now()
		remote.failure = remote.offline(err)
		return nil, remote.failure
	}
	remote.failedAt = time.Time{}
	remote.client = client
	go remote.keepAlive(client)
	return client, nil
}

func (remote *sshRunner) offline(err error) error {
	if message, known := problem.Message(err); known {
		return offlineProblem(message)
	}
	return offlineProblem(fmt.Sprintf("Can't reach %s: %v", remote.target.Host, unwrapDial(err)))
}

func (remote *sshRunner) forget(client *ssh.Client) {
	remote.mutex.Lock()
	defer remote.mutex.Unlock()
	if remote.client == client {
		remote.client = nil
	}
	client.Close()
}

func (remote *sshRunner) keepAlive(client *ssh.Client) {
	ticker := time.NewTicker(sshKeepAlive)
	defer ticker.Stop()
	for range ticker.C {
		if _, _, err := client.SendRequest("keepalive@openssh.com", true, nil); err != nil {
			remote.forget(client)
			return
		}
	}
}

func (target SSHTarget) connect(ctx context.Context) (net.Conn, error) {
	if target.Dial != nil {
		return target.Dial(ctx)
	}
	var dialer net.Dialer
	return dialer.DialContext(ctx, "tcp", target.address())
}

func DialSSH(ctx context.Context, target SSHTarget) (*ssh.Client, error) {
	saved, err := target.savedHostKey(ctx)
	if err != nil {
		return nil, err
	}
	hostKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(saved))
	if err != nil {
		return nil, fmt.Errorf("read the saved host key: %w", err)
	}
	return dialWithHostKeyCheck(ctx, target, ssh.FixedHostKey(hostKey))
}

func FetchHostKey(ctx context.Context, target SSHTarget) (string, error) {
	var seen ssh.PublicKey
	errSeen := errors.New("host key seen")
	client, err := dialWithHostKeyCheck(ctx, target, func(_ string, _ net.Addr, key ssh.PublicKey) error {
		seen = key
		return errSeen
	})
	if client != nil {
		client.Close()
	}
	if seen == nil {
		return "", fmt.Errorf("connect to %s: %w", target.address(), err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(seen))), nil
}

func dialWithHostKeyCheck(ctx context.Context, target SSHTarget, check ssh.HostKeyCallback) (*ssh.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, target.dialTimeout())
	defer cancel()
	connection, err := target.connect(ctx)
	if err != nil {
		return nil, err
	}
	if deadline, has := ctx.Deadline(); has {
		connection.SetDeadline(deadline)
	}
	config := &ssh.ClientConfig{
		User:            target.User,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(target.Signer)},
		HostKeyCallback: check,
		Timeout:         target.dialTimeout(),
	}
	clientConnection, channels, requests, err := ssh.NewClientConn(connection, target.address(), config)
	if err != nil {
		connection.Close()
		return nil, err
	}
	connection.SetDeadline(time.Time{})
	return ssh.NewClient(clientConnection, channels, requests), nil
}

func unwrapDial(err error) string {
	var systemError *os.SyscallError
	if errors.As(err, &systemError) {
		return systemError.Err.Error()
	}
	var networkError *net.OpError
	if errors.As(err, &networkError) && networkError.Err != nil {
		return networkError.Err.Error()
	}
	return err.Error()
}
