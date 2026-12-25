package cloud

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type fakeEndpoint struct {
	token        chan string
	dropFirst    bool
	swapReplies  bool
	closeOnReady bool
}

func (endpoint *fakeEndpoint) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	socket, err := websocket.Accept(writer, request, nil)
	if err != nil {
		return
	}
	defer socket.CloseNow()
	socket.SetReadLimit(tunnelMessageLimit)
	ctx := request.Context()
	_, opening, err := socket.Read(ctx)
	if err != nil {
		return
	}
	var opened openRequest
	json.Unmarshal(opening, &opened)
	endpoint.token <- opened.TokenValue
	endpoint.reply(ctx, socket, 0, payloadHandshakeRequest, []byte(`{"RequestedClientActions":[{"ActionType":"SessionType"}]}`))
	endpoint.echo(ctx, socket)
}

func (endpoint *fakeEndpoint) reply(ctx context.Context, socket *websocket.Conn, sequence int64, payloadType uint32, payload []byte) {
	message := frame{kind: frameTypeOutput, sequence: sequence, id: newFrameID(), payloadType: payloadType, payload: payload}
	socket.Write(ctx, websocket.MessageBinary, message.encode(time.Now()))
}

func (endpoint *fakeEndpoint) echo(ctx context.Context, socket *websocket.Conn) {
	received := newInbox()
	sequence := int64(1)
	dropped := false
	held := []byte(nil)
	for {
		_, encoded, err := socket.Read(ctx)
		if err != nil {
			return
		}
		message, err := decodeFrame(encoded)
		if err != nil || message.kind != frameTypeInput {
			continue
		}
		if endpoint.dropFirst && !dropped && message.payloadType == payloadOutput {
			dropped = true
			continue
		}
		received.accept(message)
		acknowledged, _ := json.Marshal(acknowledgement{AcknowledgedMessageSequenceNumber: message.sequence})
		socket.Write(ctx, websocket.MessageBinary, frame{kind: frameTypeAcknowledge, id: newFrameID(), payload: acknowledged}.encode(time.Now()))
		for len(received.ordered) > 0 {
			next, _ := received.next()
			switch {
			case next.payloadType == payloadHandshakeResponse && endpoint.closeOnReady:
				socket.Write(ctx, websocket.MessageBinary, frame{kind: frameTypeClosed, id: newFrameID()}.encode(time.Now()))
			case next.payloadType == payloadHandshakeResponse:
				endpoint.reply(ctx, socket, sequence, payloadHandshakeComplete, []byte(`{}`))
				sequence++
			case next.payloadType == payloadOutput && endpoint.swapReplies && held == nil:
				held = next.payload
			case next.payloadType == payloadOutput && held != nil:
				endpoint.reply(ctx, socket, sequence+1, payloadOutput, next.payload)
				endpoint.reply(ctx, socket, sequence, payloadOutput, held)
				sequence += 2
				held = nil
			case next.payloadType == payloadOutput:
				endpoint.reply(ctx, socket, sequence, payloadOutput, next.payload)
				sequence++
			}
		}
	}
}

func openFakeTunnel(t *testing.T, endpoint *fakeEndpoint) (net.Conn, error) {
	t.Helper()
	endpoint.token = make(chan string, 1)
	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return OpenTunnel(ctx, Access{StreamURL: strings.Replace(server.URL, "http", "ws", 1), Token: "ticket"})
}

func mustOpenFakeTunnel(t *testing.T, endpoint *fakeEndpoint) net.Conn {
	t.Helper()
	connection, err := openFakeTunnel(t, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	connection.SetDeadline(time.Now().Add(20 * time.Second))
	return connection
}

func TestTunnelSendsItsTokenAndCarriesDataBothWays(t *testing.T) {
	endpoint := &fakeEndpoint{}
	connection := mustOpenFakeTunnel(t, endpoint)
	if token := <-endpoint.token; token != "ticket" {
		t.Fatalf("token = %q", token)
	}
	sent := make([]byte, 20*tunnelChunk+17)
	rand.Read(sent)
	go connection.Write(sent)
	received := make([]byte, len(sent))
	if _, err := io.ReadFull(connection, received); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sent, received) {
		t.Fatal("the data changed on its way through the tunnel")
	}
}

func TestTunnelSendsALostMessageAgain(t *testing.T) {
	connection := mustOpenFakeTunnel(t, &fakeEndpoint{dropFirst: true})
	go connection.Write([]byte("hello"))
	received := make([]byte, 5)
	if _, err := io.ReadFull(connection, received); err != nil || string(received) != "hello" {
		t.Fatalf("received %q, %v", received, err)
	}
}

func TestTunnelPutsMessagesBackInOrder(t *testing.T) {
	connection := mustOpenFakeTunnel(t, &fakeEndpoint{swapReplies: true})
	go func() {
		connection.Write([]byte("first "))
		connection.Write([]byte("second"))
	}()
	received := make([]byte, 12)
	if _, err := io.ReadFull(connection, received); err != nil || string(received) != "first second" {
		t.Fatalf("received %q, %v", received, err)
	}
}

func TestTunnelReportsASandboxThatHangsUp(t *testing.T) {
	if _, err := openFakeTunnel(t, &fakeEndpoint{closeOnReady: true}); err == nil {
		t.Fatal("the tunnel opened")
	}
}

func TestFrameKeepsItsFields(t *testing.T) {
	sent := frame{kind: frameTypeInput, sequence: 7, flags: frameFlagsFirst, id: newFrameID(), payloadType: payloadOutput, payload: []byte("data")}
	received, err := decodeFrame(sent.encode(time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	if received.kind != sent.kind || received.sequence != 7 || received.flags != sent.flags || received.id != sent.id || string(received.payload) != "data" {
		t.Fatalf("received %+v", received)
	}
}

func TestDecodeFrameRefusesAShortMessage(t *testing.T) {
	encoded := frame{kind: frameTypeInput, payload: []byte("data")}.encode(time.Now())
	for _, length := range []int{0, 60, len(encoded) - 1} {
		if _, err := decodeFrame(encoded[:length]); err == nil {
			t.Fatalf("accepted %d bytes", length)
		}
	}
}

func TestTunnelGivesUpWhenNothingIsConfirmedForHalfAMinute(t *testing.T) {
	box := newOutbox()
	start := time.Now()
	box.add(payloadOutput, []byte("lost"), start)
	box.overdue(start.Add(giveUpAfter - time.Second))

	early := box.isAbandoned(start.Add(giveUpAfter - time.Second))
	late := box.isAbandoned(start.Add(giveUpAfter))
	box.acknowledge(0)

	if early || !late || box.isAbandoned(start.Add(giveUpAfter)) {
		t.Fatalf("got %v and %v", early, late)
	}
}
