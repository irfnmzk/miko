package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
)

func (server *Server) answerCard(writer http.ResponseWriter, request *http.Request) {
	var body api.AnswerCardRequest
	if !readJSON(writer, request, &body) {
		return
	}
	chatSessionID := request.PathValue("id")
	card, err := server.sessions.AnswerCard(request.Context(), chatSessionID, request.PathValue("itemId"), body.Answer)
	if err != nil {
		writeError(writer, err)
		return
	}
	answered := session.APIItem(card)
	if answered.Card != nil {
		server.bots.PublishBot(request.Context(), answered.Card.BotID)
	}
	server.groups.PublishOfSession(request.Context(), chatSessionID)
	writeJSON(writer, http.StatusOK, answered)
}
