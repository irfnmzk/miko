package device

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"

	"golang.org/x/crypto/ssh"
)

type ServerConfig struct {
	HostKey   ssh.Signer
	ServerKey ssh.PublicKey
	Runtime   string
}

var errWrongServer = errors.New("this server's key is not the one the device paired with")

func Serve(ctx context.Context, connection net.Conn, config ServerConfig) error {
	sshConfig := &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if !bytes.Equal(key.Marshal(), config.ServerKey.Marshal()) {
				return nil, errWrongServer
			}
			return &ssh.Permissions{}, nil
		},
	}
	sshConfig.AddHostKey(config.HostKey)
	serverConnection, channels, requests, err := ssh.NewServerConn(connection, sshConfig)
	if err != nil {
		return fmt.Errorf("ssh handshake: %w", err)
	}
	defer serverConnection.Close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		<-ctx.Done()
		serverConnection.Close()
	}()
	go answerGlobalRequests(requests)
	for newChannel := range channels {
		switch newChannel.ChannelType() {
		case "session":
			go serveSession(ctx, newChannel, config.Runtime)
		case "direct-tcpip":
			go forwardToLoopback(ctx, newChannel)
		default:
			newChannel.Reject(ssh.UnknownChannelType, "not allowed on this device")
		}
	}
	return serverConnection.Wait()
}

func answerGlobalRequests(requests <-chan *ssh.Request) {
	for request := range requests {
		if request.WantReply {
			request.Reply(false, nil)
		}
	}
}

type forwardRequest struct {
	Host       string
	Port       uint32
	OriginHost string
	OriginPort uint32
}

var loopbackHosts = map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}

func forwardToLoopback(ctx context.Context, newChannel ssh.NewChannel) {
	var request forwardRequest
	if err := ssh.Unmarshal(newChannel.ExtraData(), &request); err != nil || !loopbackHosts[request.Host] {
		newChannel.Reject(ssh.Prohibited, "only this device's loopback ports can be reached")
		return
	}
	var dialer net.Dialer
	target, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(request.Host, strconv.Itoa(int(request.Port))))
	if err != nil {
		newChannel.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	defer target.Close()
	channel, channelRequests, err := newChannel.Accept()
	if err != nil {
		return
	}
	defer channel.Close()
	go ssh.DiscardRequests(channelRequests)
	copied := make(chan struct{}, 2)
	go func() {
		io.Copy(target, channel)
		copied <- struct{}{}
	}()
	go func() {
		io.Copy(channel, target)
		copied <- struct{}{}
	}()
	select {
	case <-copied:
	case <-ctx.Done():
	}
}
