package computer

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

func newRemoteFakeDocker(t *testing.T, server sshServer) *fakeDocker {
	t.Helper()
	needsPOSIXShell(t)
	state := t.TempDir()
	t.Setenv(fakeDockerVariable, state)
	options := testOptions()
	target := server.target(t)
	options.SSH = &target
	computer := New(options)
	t.Cleanup(computer.Close)
	return &fakeDocker{state: state, computer: computer}
}

func TestAComputerOverSSHRunsTheSameDockerCommandsOnTheOtherMachine(t *testing.T) {
	fake := newRemoteFakeDocker(t, newSSHServer(t))
	path := filepath.Join(filepath.FromSlash("/home/user/.miko/bots"), "bot1", "home", "it's notes.md")

	if err := fake.computer.Ensure(context.Background()); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	writeErr := fake.computer.WriteFile(context.Background(), path, strings.NewReader("over ssh"))
	content, readErr := fake.computer.ReadFile(context.Background(), path)

	if writeErr != nil || readErr != nil || string(content) != "over ssh" {
		t.Fatalf("expected the file written and read over ssh, got %q, %v, %v", content, writeErr, readErr)
	}
	if !fake.calledWith("run --detach --name miko-computer-test") {
		t.Fatalf("expected the container created over ssh, got %v", fake.calls())
	}
}

func TestACommandOverSSHReportsItsExitCodeAndOutput(t *testing.T) {
	fake := newRemoteFakeDocker(t, newSSHServer(t))
	fake.running()

	process, err := fake.computer.Start(context.Background(), harness.MachineCommand{Line: "ls", Directory: "/home/user/.miko/bots/abc/home"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	<-process.Done()

	if process.ExitCode() != 3 || !strings.Contains(string(process.Output()), "ran ls") {
		t.Fatalf("unexpected result: exit %d, output %q", process.ExitCode(), process.Output())
	}
}

func TestAChangedHostKeyIsRefused(t *testing.T) {
	server := newSSHServer(t)
	other := newSSHServer(t)
	target := server.target(t)
	target.HostKey = other.hostKey

	_, err := DialSSH(context.Background(), target)

	if err == nil || !strings.Contains(err.Error(), "host key") {
		t.Fatalf("expected the host key refused, got %v", err)
	}
}

func TestTheHostKeyCanBeFetchedBeforeItIsTrusted(t *testing.T) {
	server := newSSHServer(t)
	target := server.target(t)
	target.HostKey = ""

	hostKey, err := FetchHostKey(context.Background(), target)

	if err != nil || hostKey != strings.TrimSpace(server.hostKey) {
		t.Fatalf("expected the server's host key, got %q, %v", hostKey, err)
	}
}

func TestAnUnreachableComputerIsOfflineAndFailsFastAfterTheFirstTry(t *testing.T) {
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	address := listener.Addr().String()
	listener.Close()
	server := sshServer{address: address, hostKey: newSSHServer(t).hostKey, userSigner: newSigner(t)}
	fake := newRemoteFakeDocker(t, server)

	first := fake.computer.Ensure(context.Background())
	startedAt := time.Now()
	second := fake.computer.Ensure(context.Background())

	if !IsOffline(first) || !IsOffline(second) {
		t.Fatalf("expected offline errors, got %v and %v", first, second)
	}
	if time.Since(startedAt) > 100*time.Millisecond {
		t.Fatal("expected the second try to fail at once")
	}
}

func TestTheScreenIsDialedThroughTheSSHConnection(t *testing.T) {
	screen, _ := net.Listen("tcp", "127.0.0.1:0")
	defer screen.Close()
	go func() {
		connection, err := screen.Accept()
		if err != nil {
			return
		}
		connection.Write([]byte("RFB"))
		connection.Close()
	}()
	fake := newRemoteFakeDocker(t, newSSHServer(t))

	connection, err := fake.computer.DialScreen(context.Background(), screen.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer connection.Close()
	banner := make([]byte, 3)
	connection.Read(banner)

	if string(banner) != "RFB" {
		t.Fatalf("expected the screen's banner, got %q", banner)
	}
}

func TestMissingDockerOnTheOtherMachineIsReportedAsOffline(t *testing.T) {
	fake := newRemoteFakeDocker(t, newSSHServer(t))
	fake.computer.runner.(*sshRunner).command = filepath.Join(t.TempDir(), "docker")

	err := fake.computer.Check(context.Background())

	if !IsOffline(err) || !strings.Contains(err.Error(), "is not installed on 127.0.0.1") {
		t.Fatalf("expected docker missing, got %v", err)
	}
}

func TestLeadingArgumentsComeBeforeEachCommand(t *testing.T) {
	remote := newSSHRunner(SSHTarget{}, "/usr/bin/docker", "--host", "unix:///run/docker.sock")
	if line := remote.commandLine([]string{"ps"}); line != "'/usr/bin/docker' '--host' 'unix:///run/docker.sock' 'ps'" {
		t.Fatalf("got %s", line)
	}
}
