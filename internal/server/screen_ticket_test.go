package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAScreenTicketWorksOnceForItsOwnBot(t *testing.T) {
	tickets := newScreenTickets()
	ticket, err := tickets.issue("member", "session", "bot-1")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if _, valid := tickets.take(ticket, "bot-2"); valid {
		t.Fatal("a ticket opened another bot's screen")
	}
	ticket, _ = tickets.issue("member", "session", "bot-1")
	found, valid := tickets.take(ticket, "bot-1")
	if !valid || found.memberID != "member" || found.sessionID != "session" {
		t.Fatalf("take = %+v, %v", found, valid)
	}
	if _, valid := tickets.take(ticket, "bot-1"); valid {
		t.Fatal("a ticket worked twice")
	}
}

func TestAScreenTicketExpiresAfterThirtySeconds(t *testing.T) {
	tickets := newScreenTickets()
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	tickets.now = func() time.Time { return now }
	ticket, _ := tickets.issue("member", "session", "bot-1")
	now = now.Add(screenTicketLifetime + time.Second)
	if _, valid := tickets.take(ticket, "bot-1"); valid {
		t.Fatal("an old ticket still worked")
	}
}

func TestTheTicketIsReadFromTheWebSocketProtocols(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/bots/bot-1/screen", nil)
	request.Header.Set("Sec-WebSocket-Protocol", "binary, miko-ticket.abc123")
	if ticket := ticketFromProtocols(request); ticket != "abc123" {
		t.Fatalf("ticket = %q", ticket)
	}
	if botID, isScreen := screenBotID(request.URL.Path); !isScreen || botID != "bot-1" {
		t.Fatalf("bot = %q, %v", botID, isScreen)
	}
	if _, isScreen := screenBotID("/api/bots/bot-1/screen-ticket"); isScreen {
		t.Fatal("the ticket route counted as the screen")
	}
}
