package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listModelEndpoints(writer http.ResponseWriter, request *http.Request) {
	endpoints, err := server.endpoints.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, endpoints)
}

func (server *Server) listModelProviders(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, server.endpoints.Providers())
}

func (server *Server) addModelEndpoint(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateModelEndpointRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.endpoints.Add(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) removeModelEndpoint(writer http.ResponseWriter, request *http.Request) {
	if err := server.endpoints.Remove(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) refreshModelEndpoint(writer http.ResponseWriter, request *http.Request) {
	refreshed, err := server.endpoints.Refresh(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, refreshed)
}

func (server *Server) pinEndpointModel(writer http.ResponseWriter, request *http.Request) {
	var body api.PinEndpointModelRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.endpoints.SetPinned(request.Context(), request.PathValue("id"), body); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) setModelVision(writer http.ResponseWriter, request *http.Request) {
	var body api.SetModelVisionRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.endpoints.SetVision(request.Context(), request.PathValue("id"), body); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) listEndpointModels(writer http.ResponseWriter, request *http.Request) {
	models, err := server.endpoints.Models(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, models)
}

func (server *Server) dollarSpending(writer http.ResponseWriter, request *http.Request) {
	spending, err := server.usage.Dollars(request.Context(), request.URL.Query().Get("harness"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, spending)
}
