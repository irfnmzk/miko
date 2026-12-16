package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
)

func (server *Server) addPushRoutes(routes *http.ServeMux) {
	routes.HandleFunc("GET /api/push/key", server.pushKey)
	routes.HandleFunc("POST /api/push/subscriptions", server.subscribePush)
	routes.HandleFunc("DELETE /api/push/subscriptions", server.unsubscribePush)
	routes.HandleFunc("POST /api/push/test", server.testPush)
}

func (server *Server) pushKey(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.push.PublicKey())
}

func (server *Server) subscribePush(writer http.ResponseWriter, request *http.Request) {
	var body api.PushSubscription
	if !readJSON(writer, request, &body) {
		return
	}
	ctx := request.Context()
	if err := server.push.Subscribe(ctx, member.CurrentID(ctx), currentSession(request), body); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) unsubscribePush(writer http.ResponseWriter, request *http.Request) {
	var body api.RemovePushSubscriptionRequest
	if !readJSON(writer, request, &body) {
		return
	}
	ctx := request.Context()
	if err := server.push.Unsubscribe(ctx, member.CurrentID(ctx), body.Endpoint); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) testPush(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	result, err := server.push.SendTest(ctx, member.CurrentID(ctx))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}
