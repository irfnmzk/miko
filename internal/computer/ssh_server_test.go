package computer

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os/exec"
	"strconv"
	"testing"

	"golang.org/x/crypto/ssh"
)

type sshServer struct {
	address    string
	hostKey    string
	userSigner ssh.Signer
}

func newSSHServer(t *testing.T) sshServer {
	t.Helper()
	needsPOSIXShell(t)
	hostSigner := newSigner(t)
	userSigner := newSigner(t)
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), userSigner.PublicKey().Marshal()) {
				return nil, nil
			}
			return nil, errors.New("unknown key")
		},
	}
	config.AddHostKey(hostSigner)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })
	go acceptSSH(listener, config)
	return sshServer{
		address:    listener.Addr().String(),
		hostKey:    string(ssh.MarshalAuthorizedKey(hostSigner.PublicKey())),
		userSigner: userSigner,
	}
}

func newSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("make key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatalf("make signer: %v", err)
	}
	return signer
}

func (server sshServer) target(t *testing.T) SSHTarget {
	t.Helper()
	host, port, _ := net.SplitHostPort(server.address)
	number, _ := strconv.Atoi(port)
	return SSHTarget{Host: host, Port: number, User: "miko", HostKey: server.hostKey, Signer: server.userSigner}
}

func acceptSSH(listener net.Listener, config *ssh.ServerConfig) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		go serveSSH(connection, config)
	}
}

func serveSSH(connection net.Conn, config *ssh.ServerConfig) {
	_, channels, requests, err := ssh.NewServerConn(connection, config)
	if err != nil {
		connection.Close()
		return
	}
	go ssh.DiscardRequests(requests)
	for newChannel := range channels {
		switch newChannel.ChannelType() {
		case "session":
			go serveSession(newChannel)
		case "direct-tcpip":
			go serveForward(newChannel)
		default:
			newChannel.Reject(ssh.UnknownChannelType, "unsupported")
		}
	}
}

func serveSession(newChannel ssh.NewChannel) {
	channel, requests, err := newChannel.Accept()
	if err != nil {
		return
	}
	defer channel.Close()
	for request := range requests {
		if request.Type != "exec" {
			request.Reply(false, nil)
			continue
		}
		request.Reply(true, nil)
		runExec(channel, string(request.Payload[4:]))
		return
	}
}

func runExec(channel ssh.Channel, line string) {
	command := exec.Command("sh", "-c", line)
	command.Stdin = channel
	command.Stdout = channel
	command.Stderr = channel.Stderr()
	command.Run()
	status := make([]byte, 4)
	binary.BigEndian.PutUint32(status, uint32(command.ProcessState.ExitCode()))
	channel.SendRequest("exit-status", false, status)
}

func serveForward(newChannel ssh.NewChannel) {
	var target struct {
		Host       string
		Port       uint32
		OriginHost string
		OriginPort uint32
	}
	if err := ssh.Unmarshal(newChannel.ExtraData(), &target); err != nil {
		newChannel.Reject(ssh.ConnectionFailed, "bad request")
		return
	}
	upstream, err := net.Dial("tcp", net.JoinHostPort(target.Host, strconv.Itoa(int(target.Port))))
	if err != nil {
		newChannel.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	channel, requests, err := newChannel.Accept()
	if err != nil {
		upstream.Close()
		return
	}
	go ssh.DiscardRequests(requests)
	go func() {
		io.Copy(upstream, channel)
		upstream.Close()
	}()
	io.Copy(channel, upstream)
	channel.Close()
}
