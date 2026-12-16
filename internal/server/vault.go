package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

const secretFormLimit = 2 << 20

func (server *Server) showVault(writer http.ResponseWriter, request *http.Request) {
	vault, err := server.vault.Vault(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, vault)
}

func (server *Server) saveSecret(writer http.ResponseWriter, request *http.Request) {
	var body api.SaveSecretRequest
	if !readJSONLimit(writer, request, &body, secretFormLimit) {
		return
	}
	saved, err := server.vault.Save(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, saved)
}

func (server *Server) deleteSecret(writer http.ResponseWriter, request *http.Request) {
	if err := server.vault.Delete(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) setAlwaysAllowSecrets(writer http.ResponseWriter, request *http.Request) {
	var body api.SetAlwaysAllowRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.vault.SetAlwaysAllow(request.Context(), request.PathValue("id"), body.AlwaysAllow); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) approveSecretCard(writer http.ResponseWriter, request *http.Request) {
	var body api.ApproveSecretRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.vault.Approve(request.Context(), request.PathValue("itemId"), body.Always); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) rejectSecretCard(writer http.ResponseWriter, request *http.Request) {
	if err := server.vault.Reject(request.Context(), request.PathValue("itemId")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) fillSecretCard(writer http.ResponseWriter, request *http.Request) {
	var body api.SaveSecretRequest
	if !readJSONLimit(writer, request, &body, secretFormLimit) {
		return
	}
	if err := server.vault.FillForm(request.Context(), request.PathValue("itemId"), body.Fields); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
