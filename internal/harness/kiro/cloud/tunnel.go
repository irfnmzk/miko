package cloud

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	tunnelClientVersion = "1.2.0.0"
	tunnelSchemaVersion = "1.0"
	tunnelChunk         = 32 * 1024
	tunnelMessageLimit  = 1 << 20
	tunnelWriteTimeout  = 30 * time.Second
	resendCheckEvery    = 500 * time.Millisecond
	sessionTypeAction   = "SessionType"
	actionSucceeded     = 1
	actionUnsupported   = 3
)

var errTunnelClosed = errors.New("the tunnel to the sandbox closed")

type Access struct {
	StreamURL string
	Token     string
}

type tunnel struct {
	socket    *websocket.Conn
	inbox     *inbox
	outbox    *outbox
	inside    net.Conn
	ready     chan struct{}
	readyOnce sync.Once
	closed    chan struct{}
	closeOnce sync.Once
}

type openRequest struct {
	MessageSchemaVersion string
	RequestID            string `json:"RequestId"`
	TokenValue           string
	ClientID             string `json:"ClientId"`
	ClientVersion        string
}

type handshakeRequest struct {
	RequestedClientActions []struct{ ActionType string }
}

type processedAction struct {
	ActionType   string
	ActionStatus int
	ActionResult any
	Error        string
}

type handshakeResponse struct {
	ClientVersion          string
	ProcessedClientActions []processedAction
	Errors                 []string
}

type acknowledgement struct {
	AcknowledgedMessageType           string
	AcknowledgedMessageID             string `json:"AcknowledgedMessageId"`
	AcknowledgedMessageSequenceNumber int64
	IsSequentialMessage               bool
}

func OpenTunnel(ctx context.Context, access Access) (net.Conn, error) {
	socket, _, err := websocket.Dial(ctx, access.StreamURL, nil)
	if err != nil {
		return nil, errors.New("connect to the sandbox's tunnel failed")
	}
	socket.SetReadLimit(tunnelMessageLimit)
	outside, inside := net.Pipe()
	opened := &tunnel{socket: socket, inbox: newInbox(), outbox: newOutbox(), inside: inside, ready: make(chan struct{}), closed: make(chan struct{})}
	if err := opened.introduce(ctx, access.Token); err != nil {
		opened.close()
		return nil, err
	}
	go opened.receive()
	go opened.handleInOrder()
	go opened.resend()
	select {
	case <-opened.ready:
		go opened.forward()
		return outside, nil
	case <-opened.closed:
		return nil, errTunnelClosed
	case <-ctx.Done():
		opened.close()
		return nil, fmt.Errorf("wait for the sandbox's tunnel: %w", ctx.Err())
	}
}

func (open *tunnel) introduce(ctx context.Context, token string) error {
	request, err := json.Marshal(openRequest{
		MessageSchemaVersion: tunnelSchemaVersion, RequestID: newFrameID().String(), TokenValue: token,
		ClientID: newFrameID().String(), ClientVersion: tunnelClientVersion,
	})
	if err != nil {
		return fmt.Errorf("encode tunnel request: %w", err)
	}
	if err := open.socket.Write(ctx, websocket.MessageText, request); err != nil {
		return fmt.Errorf("open the sandbox's tunnel: %w", err)
	}
	return nil
}

func (open *tunnel) receive() {
	defer open.close()
	for {
		_, encoded, err := open.socket.Read(context.Background())
		if err != nil {
			return
		}
		message, err := decodeFrame(encoded)
		if err != nil {
			continue
		}
		switch message.kind {
		case frameTypeClosed:
			open.inbox.close()
			return
		case frameTypeAcknowledge:
			open.acknowledged(message)
		case frameTypeOutput:
			if !open.inbox.accept(message) {
				continue
			}
			if err := open.acknowledge(message); err != nil {
				return
			}
		}
	}
}

func (open *tunnel) acknowledged(message frame) {
	var received acknowledgement
	if err := json.Unmarshal(message.payload, &received); err != nil {
		return
	}
	open.outbox.acknowledge(received.AcknowledgedMessageSequenceNumber)
}

func (open *tunnel) acknowledge(message frame) error {
	payload, err := json.Marshal(acknowledgement{
		AcknowledgedMessageType: message.kind, AcknowledgedMessageID: message.id.String(),
		AcknowledgedMessageSequenceNumber: message.sequence, IsSequentialMessage: true,
	})
	if err != nil {
		return fmt.Errorf("encode acknowledgement: %w", err)
	}
	reply := frame{kind: frameTypeAcknowledge, flags: frameFlagsAcknowledge, id: newFrameID(), payload: payload}
	return open.write(reply.encode(time.Now()))
}

func (open *tunnel) handleInOrder() {
	defer open.close()
	for {
		message, more := open.inbox.next()
		if !more {
			return
		}
		if err := open.handle(message); err != nil {
			return
		}
	}
}

func (open *tunnel) handle(message frame) error {
	switch message.payloadType {
	case payloadHandshakeRequest:
		return open.answerHandshake(message.payload)
	case payloadHandshakeComplete:
		open.readyOnce.Do(func() { close(open.ready) })
	case payloadOutput:
		_, err := open.inside.Write(message.payload)
		return err
	}
	return nil
}

func (open *tunnel) answerHandshake(payload []byte) error {
	var request handshakeRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return fmt.Errorf("read tunnel handshake: %w", err)
	}
	response := handshakeResponse{ClientVersion: tunnelClientVersion, ProcessedClientActions: []processedAction{}, Errors: []string{}}
	for _, action := range request.RequestedClientActions {
		response.ProcessedClientActions = append(response.ProcessedClientActions, processAction(action.ActionType))
	}
	answer, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("encode tunnel handshake: %w", err)
	}
	return open.send(payloadHandshakeResponse, answer)
}

func processAction(kind string) processedAction {
	if kind == sessionTypeAction {
		return processedAction{ActionType: kind, ActionStatus: actionSucceeded}
	}
	return processedAction{ActionType: kind, ActionStatus: actionUnsupported, Error: "unsupported action"}
}

func (open *tunnel) forward() {
	defer open.close()
	buffer := make([]byte, tunnelChunk)
	for {
		count, err := open.inside.Read(buffer)
		if err != nil {
			open.terminate()
			return
		}
		if err := open.send(payloadOutput, buffer[:count]); err != nil {
			return
		}
	}
}

func (open *tunnel) terminate() {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, flagTerminate)
	open.send(payloadFlag, payload)
}

func (open *tunnel) send(payloadType uint32, payload []byte) error {
	encoded, accepted := open.outbox.add(payloadType, payload, time.Now())
	if !accepted {
		return errTunnelClosed
	}
	return open.write(encoded)
}

func (open *tunnel) write(encoded []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), tunnelWriteTimeout)
	defer cancel()
	return open.socket.Write(ctx, websocket.MessageBinary, encoded)
}

func (open *tunnel) resend() {
	ticker := time.NewTicker(resendCheckEvery)
	defer ticker.Stop()
	for {
		select {
		case <-open.closed:
			return
		case <-ticker.C:
		}
		if open.outbox.isAbandoned(time.Now()) {
			open.close()
			return
		}
		for _, encoded := range open.outbox.overdue(time.Now()) {
			if err := open.write(encoded); err != nil {
				open.close()
				return
			}
		}
	}
}

func (open *tunnel) close() {
	open.closeOnce.Do(func() {
		close(open.closed)
		open.inbox.close()
		open.outbox.close()
		open.inside.Close()
		open.socket.CloseNow()
	})
}
