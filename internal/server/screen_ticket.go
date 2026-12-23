package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
)

const (
	screenTicketLifetime = 30 * time.Second
	screenTicketPrefix   = "miko-ticket."
)

type screenTicket struct {
	memberID  string
	sessionID string
	botID     string
	expiresAt time.Time
}

type screenTickets struct {
	mutex   sync.Mutex
	tickets map[string]screenTicket
	now     func() time.Time
}

func newScreenTickets() *screenTickets {
	return &screenTickets{tickets: map[string]screenTicket{}, now: time.Now}
}

func ticketHash(ticket string) string {
	digest := sha256.Sum256([]byte(ticket))
	return hex.EncodeToString(digest[:])
}

func (tickets *screenTickets) issue(memberID string, sessionID string, botID string) (string, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	ticket := base64.RawURLEncoding.EncodeToString(random)
	tickets.mutex.Lock()
	defer tickets.mutex.Unlock()
	tickets.dropExpired()
	tickets.tickets[ticketHash(ticket)] = screenTicket{memberID: memberID, sessionID: sessionID, botID: botID, expiresAt: tickets.now().Add(screenTicketLifetime)}
	return ticket, nil
}

func (tickets *screenTickets) take(ticket string, botID string) (screenTicket, bool) {
	tickets.mutex.Lock()
	defer tickets.mutex.Unlock()
	key := ticketHash(ticket)
	found, exists := tickets.tickets[key]
	delete(tickets.tickets, key)
	if !exists || found.botID != botID || tickets.now().After(found.expiresAt) {
		return screenTicket{}, false
	}
	return found, true
}

func (tickets *screenTickets) dropExpired() {
	now := tickets.now()
	for key, ticket := range tickets.tickets {
		if now.After(ticket.expiresAt) {
			delete(tickets.tickets, key)
		}
	}
}

func ticketFromProtocols(request *http.Request) string {
	for _, header := range request.Header.Values("Sec-WebSocket-Protocol") {
		for _, protocol := range strings.Split(header, ",") {
			if ticket, found := strings.CutPrefix(strings.TrimSpace(protocol), screenTicketPrefix); found {
				return ticket
			}
		}
	}
	return ""
}

func screenBotID(path string) (string, bool) {
	rest, found := strings.CutPrefix(path, "/api/bots/")
	if !found {
		return "", false
	}
	botID, tail, found := strings.Cut(rest, "/")
	return botID, found && tail == "screen" && botID != ""
}

func (server *Server) newScreenTicket(writer http.ResponseWriter, request *http.Request) {
	ticket, err := server.screenTickets.issue(member.CurrentID(request.Context()), currentSession(request), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, api.ScreenTicket{Ticket: ticket})
}
