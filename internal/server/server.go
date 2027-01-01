package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/irfnmzk/miko/internal/account"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/auth"
	"github.com/irfnmzk/miko/internal/bot"
	"github.com/irfnmzk/miko/internal/connection"
	"github.com/irfnmzk/miko/internal/endpoint"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/push"
	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/section"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/setup"
	"github.com/irfnmzk/miko/internal/sharing"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
	"github.com/irfnmzk/miko/internal/usage"
	"github.com/irfnmzk/miko/internal/vault"
	"github.com/irfnmzk/miko/internal/watcher"
)

type Server struct {
	cliStatuses   map[string]func(ctx context.Context) api.CLIStatus
	bots          *bot.Service
	sections      *section.Service
	connections   *connection.Service
	vault         *vault.Service
	fleet         *fleet.Service
	setup         *setup.Service
	usage         *usage.Service
	accounts      *account.Service
	endpoints     *endpoint.Service
	routines      *routine.Service
	watchers      *watcher.Service
	threads       *thread.Service
	sessions      *session.Service
	screens       ScreenFinder
	auth          *auth.Service
	members       *member.Service
	store         *store.Store
	push          *push.Service
	hosting       api.Hosting
	sharing       *sharing.Service
	screenTickets *screenTickets
	cookie        sessionCookie
	userInterface fs.FS
}

type Dependencies struct {
	ListenAddress string
	AllowedHosts  []string
	Routines      *routine.Service
	Watchers      *watcher.Service
	Threads       *thread.Service
	Bots          *bot.Service
	Sections      *section.Service
	Connections   *connection.Service
	Vault         *vault.Service
	Fleet         *fleet.Service
	Setup         *setup.Service
	Usage         *usage.Service
	CLIStatuses   map[string]func(ctx context.Context) api.CLIStatus
	Accounts      *account.Service
	Endpoints     *endpoint.Service
	Auth          *auth.Service
	Members       *member.Service
	Store         *store.Store
	Sessions      *session.Service
	Hub           *Hub
	Push          *push.Service
	Screens       ScreenFinder
	Hosting       api.Hosting
	Sharing       *sharing.Service
	SessionCookie string
	UserInterface fs.FS
}

func New(dependencies Dependencies) http.Handler {
	server := &Server{routines: dependencies.Routines, watchers: dependencies.Watchers, threads: dependencies.Threads, bots: dependencies.Bots, sections: dependencies.Sections, connections: dependencies.Connections, vault: dependencies.Vault, fleet: dependencies.Fleet, setup: dependencies.Setup, usage: dependencies.Usage, cliStatuses: dependencies.CLIStatuses, accounts: dependencies.Accounts, endpoints: dependencies.Endpoints, sessions: dependencies.Sessions, screens: dependencies.Screens, auth: dependencies.Auth, members: dependencies.Members, store: dependencies.Store, push: dependencies.Push, hosting: dependencies.Hosting, sharing: dependencies.Sharing, screenTickets: newScreenTickets(), cookie: newSessionCookie(dependencies.SessionCookie), userInterface: dependencies.UserInterface}
	hub := dependencies.Hub
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/sessions", server.listSessions)
	routes.HandleFunc("GET /api/sessions/{id}/items", server.guarded(server.visibleSession, server.listItems))
	routes.HandleFunc("POST /api/sessions/{id}/messages", server.guarded(server.visibleSession, server.sendMessage))
	routes.HandleFunc("POST /api/sessions/{id}/cancel", server.guarded(server.visibleSession, server.cancelTurn))
	routes.HandleFunc("POST /api/sessions/{id}/background/{jobId}/stop", server.guarded(server.visibleSession, server.stopBackground))
	routes.HandleFunc("POST /api/sessions/{id}/takeovers/{itemId}", server.guarded(server.visibleSession, server.answerTakeover))
	routes.HandleFunc("POST /api/sessions/{id}/cards/{itemId}", server.guarded(server.visibleSession, server.answerCard))
	routes.HandleFunc("GET /api/sessions/{id}/raw/{path...}", server.guarded(server.visibleSession, server.rawFile))
	routes.HandleFunc("GET /api/sessions/{id}/items/{itemId}/files/{index}", server.guarded(server.visibleSession, server.messageFile))
	routes.HandleFunc("GET /api/harnesses", server.listHarnesses)
	routes.HandleFunc("GET /api/sections", server.listSections)
	routes.HandleFunc("POST /api/sections", server.createSection)
	routes.HandleFunc("PATCH /api/sections/{id}", server.renameSection)
	routes.HandleFunc("DELETE /api/sections/{id}", server.deleteSection)
	routes.HandleFunc("GET /api/bots", server.listBots)
	routes.HandleFunc("GET /api/bots/{id}/screen", server.guarded(server.ownBot, server.streamScreen))
	routes.HandleFunc("POST /api/bots/{id}/screen-ticket", server.guarded(server.ownBot, server.newScreenTicket))
	routes.HandleFunc("GET /api/bots/{id}/browser", server.guarded(server.ownBot, server.streamPCBrowser))
	routes.HandleFunc("POST /api/bots/{id}/browser/start", server.guarded(server.ownBot, server.startPCBrowser))
	routes.HandleFunc("POST /api/bots/{id}/browser/window", server.guarded(server.ownBot, server.showPCBrowser))
	routes.HandleFunc("PUT /api/bots/{id}/screen-control", server.guarded(server.ownBot, server.holdScreen))
	routes.HandleFunc("POST /api/bots/{id}/computer/wake", server.guarded(server.ownBot, server.wakeComputer))
	routes.HandleFunc("PUT /api/bots/{id}/computer", server.guarded(server.ownBot, server.moveBot))
	routes.HandleFunc("DELETE /api/bots/{id}/computer/move", server.guarded(server.ownBot, server.dismissMove))
	routes.HandleFunc("DELETE /api/bots/{id}/computer", server.guarded(server.ownBot, server.releaseComputer))
	routes.HandleFunc("GET /api/setup", server.setupStatus)
	routes.HandleFunc("GET /api/usage", server.currentUsage)
	routes.HandleFunc("GET /api/usage/dollars", server.dollarSpending)
	routes.HandleFunc("GET /api/harnesses/{harness}", server.cliHarnessStatus)
	routes.HandleFunc("GET /api/model-providers", ownerOnly(server.listModelProviders))
	routes.HandleFunc("GET /api/model-endpoints", ownerOnly(server.listModelEndpoints))
	routes.HandleFunc("POST /api/model-endpoints", ownerOnly(server.addModelEndpoint))
	routes.HandleFunc("DELETE /api/model-endpoints/{id}", ownerOnly(server.removeModelEndpoint))
	routes.HandleFunc("POST /api/model-endpoints/{id}/refresh", ownerOnly(server.refreshModelEndpoint))
	routes.HandleFunc("PUT /api/model-endpoints/{id}/pins", ownerOnly(server.pinEndpointModel))
	routes.HandleFunc("PUT /api/model-endpoints/{id}/vision", ownerOnly(server.setModelVision))
	routes.HandleFunc("GET /api/endpoint-models", server.listEndpointModels)
	routes.HandleFunc("POST /api/agent-accounts", ownerOnly(server.addAgentAccount))
	routes.HandleFunc("PATCH /api/agent-accounts/{id}", ownerOnly(server.updateAgentAccount))
	routes.HandleFunc("DELETE /api/agent-accounts/{id}", ownerOnly(server.removeAgentAccount))
	routes.HandleFunc("GET /api/machines", server.listMachines)
	routes.HandleFunc("POST /api/machines", ownerOnly(server.addMachine))
	routes.HandleFunc("GET /api/machines/access", ownerOnly(server.machineAccess))
	routes.HandleFunc("POST /api/machines/scan", ownerOnly(server.scanMachine))
	routes.HandleFunc("DELETE /api/machines/{id}", ownerOnly(server.removeMachine))
	routes.HandleFunc("POST /api/machines/{id}/check", ownerOnly(server.checkMachine))
	routes.HandleFunc("POST /api/machines/{id}/remove-unused-images", ownerOnly(server.removeUnusedImages))
	routes.HandleFunc("GET /api/computers", server.listComputers)
	routes.HandleFunc("POST /api/computers", ownerOnly(server.addComputer))
	routes.HandleFunc("POST /api/computers/standalone", allowedWhen(server.hosting.StandaloneComputers, server.addStandalone))
	routes.HandleFunc("POST /api/computers/pc", allowedWhen(server.hosting.RegisterPC, server.registerPC))
	routes.HandleFunc("POST /api/computers/join", server.joinComputer)
	routes.HandleFunc("GET /api/computers/connect", server.connectComputer)
	routes.HandleFunc("PATCH /api/computers/{id}", server.updateComputer)
	routes.HandleFunc("PATCH /api/computers/{id}/name", server.renameComputer)
	routes.HandleFunc("DELETE /api/computers/{id}", server.removeComputer)
	routes.HandleFunc("POST /api/computers/{id}/join-token", server.newJoinToken)
	routes.HandleFunc("POST /api/computers/{id}/image-update", server.imageUpdate)
	routes.HandleFunc("POST /api/computer-requests/{id}/approve", server.approveComputerRequest)
	routes.HandleFunc("POST /api/computer-requests/{id}/reject", server.rejectComputerRequest)
	routes.HandleFunc("POST /api/computer-cards/{itemId}/reject", server.rejectComputerCard)
	routes.HandleFunc("GET /api/bots/{id}/routines", server.guarded(server.ownBot, server.listRoutines))
	routes.HandleFunc("PATCH /api/routines/{id}", server.guarded(server.ownRoutine, server.updateRoutine))
	routes.HandleFunc("POST /api/routines/{id}/run", server.guarded(server.ownRoutine, server.runRoutine))
	routes.HandleFunc("DELETE /api/routines/{id}", server.guarded(server.ownRoutine, server.deleteRoutine))
	routes.HandleFunc("GET /api/bots/{id}/watchers", server.guarded(server.ownBot, server.listWatchers))
	routes.HandleFunc("PATCH /api/watchers/{id}", server.guarded(server.ownWatcher, server.updateWatcher))
	routes.HandleFunc("DELETE /api/watchers/{id}", server.guarded(server.ownWatcher, server.deleteWatcher))
	routes.HandleFunc("GET /api/bots/{id}/tasks", server.guarded(server.visibleBot, server.listTasks))
	routes.HandleFunc("GET /api/bots/{id}/pages", server.guarded(server.visibleBot, server.listBotPages))
	routes.HandleFunc("POST /api/bots/{id}/tasks", server.guarded(server.visibleBot, server.startTask))
	routes.HandleFunc("POST /api/tasks/{id}/thread", server.guarded(server.visibleTask, server.openTaskThread))
	routes.HandleFunc("POST /api/tasks/{id}/finish", server.guarded(server.ownTask, server.finishTask))
	routes.HandleFunc("POST /api/tasks/{id}/reopen", server.guarded(server.ownTask, server.reopenTask))
	routes.HandleFunc("POST /api/tasks/{id}/stop", server.guarded(server.ownTask, server.stopTask))
	routes.HandleFunc("POST /api/bots", server.createBot)
	routes.HandleFunc("POST /api/bots/first", server.createFirstBot)
	routes.HandleFunc("PUT /api/bots/order", server.orderBots)
	routes.HandleFunc("PATCH /api/bots/{id}", server.updateBot)
	routes.HandleFunc("DELETE /api/bots/{id}", server.archiveBot)
	routes.HandleFunc("GET /api/bots/{id}/jobs", server.listJobs)
	routes.HandleFunc("POST /api/bots/{id}/jobs/{version}/restore", server.restoreJob)
	routes.HandleFunc("GET /api/bots/{id}/memory", server.botMemory)
	routes.HandleFunc("GET /api/about", server.about)
	routes.HandleFunc("GET /api/connections", server.listConnections)
	routes.HandleFunc("POST /api/connections", server.addConnection)
	routes.HandleFunc("POST /api/connections/check", server.checkServer)
	routes.HandleFunc("GET /api/connections/oauth/callback", server.finishSignIn)
	routes.HandleFunc("GET /api/connections/sign-ins/{id}", server.signInState)
	routes.HandleFunc("GET /api/connections/{id}", server.connectionDetails)
	routes.HandleFunc("DELETE /api/connections/{id}", server.removeConnection)
	routes.HandleFunc("POST /api/connections/{id}/reconnect", server.reconnect)
	routes.HandleFunc("PUT /api/connections/{id}/tools/{tool}", server.setToolRule)
	routes.HandleFunc("PUT /api/connections/{id}/bots/{botId}", server.grantConnection)
	routes.HandleFunc("DELETE /api/connections/{id}/bots/{botId}", server.revokeConnection)
	routes.HandleFunc("POST /api/connection-proposals/{id}/connect", server.connectProposal)
	routes.HandleFunc("POST /api/connection-proposals/{id}/allow", server.allowProposal)
	routes.HandleFunc("POST /api/connection-proposals/{id}/dismiss", server.dismissProposal)
	routes.HandleFunc("POST /api/connection-cards/{itemId}/dismiss", server.dismissConnectionCard)
	routes.HandleFunc("GET /api/vault", server.showVault)
	routes.HandleFunc("GET /api/vault/activity", server.listVaultActivity)
	routes.HandleFunc("POST /api/vault/secrets", server.saveSecret)
	routes.HandleFunc("DELETE /api/vault/secrets/{id}", server.deleteSecret)
	routes.HandleFunc("PUT /api/vault/bots/{id}", server.guarded(server.ownBot, server.setAlwaysAllowSecrets))
	routes.HandleFunc("POST /api/secret-cards/{itemId}/approve", server.approveSecretCard)
	routes.HandleFunc("POST /api/secret-cards/{itemId}/reject", server.rejectSecretCard)
	routes.HandleFunc("POST /api/secret-cards/{itemId}/save", server.fillSecretCard)
	routes.HandleFunc("PUT /api/sessions/{id}/selection", server.guarded(server.ownSession, server.setSelection))
	routes.HandleFunc("POST /api/sessions/{id}/commands", server.guarded(server.ownSession, server.runCommand))
	routes.HandleFunc("POST /api/attachments", server.uploadAttachment)
	routes.HandleFunc("GET /api/attachments/{attachmentId}", server.serveAttachment)
	routes.HandleFunc("GET /ws", hub.ServeWebSocket)
	routes.HandleFunc("GET /", server.serveInterface)
	if dependencies.Push != nil {
		server.addPushRoutes(routes)
	}
	var handler http.Handler = routes
	if dependencies.Auth != nil {
		server.addAuthRoutes(routes)
		handler = &gate{auth: dependencies.Auth, members: dependencies.Members, cookie: server.cookie, appOnlyAway: server.hosting.PhoneSharing, screenTickets: server.screenTickets, next: routes}
	}
	if server.sharing != nil {
		server.addSharingRoutes(routes)
		return newGuard(dependencies.ListenAddress, dependencies.AllowedHosts, handler, server.sharing.Hosts)
	}
	return newGuard(dependencies.ListenAddress, dependencies.AllowedHosts, handler, noHosts)
}

func (server *Server) listSessions(writer http.ResponseWriter, request *http.Request) {
	sessions, err := server.sessions.SessionsOf(request.Context(), member.CurrentID(request.Context()))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, sessions)
}

const itemPageSize = 200
const maximumItemPageSize = 500

func (server *Server) listItems(writer http.ResponseWriter, request *http.Request) {
	if !itemPageRequested(request) {
		items, err := server.sessions.Items(request.Context(), request.PathValue("id"))
		if err != nil {
			writeError(writer, err)
			return
		}
		writeJSON(writer, http.StatusOK, items)
		return
	}
	limit, valid := itemPageLimit(request.URL.Query().Get("limit"))
	if !valid {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: "invalid item limit"})
		return
	}
	beforeID := request.URL.Query().Get("before")
	afterID := request.URL.Query().Get("after")
	aroundID := request.URL.Query().Get("around")
	if itemCursorCount(beforeID, afterID, aroundID) > 1 {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: "before, after and around cannot be combined"})
		return
	}
	items, err := server.sessions.ItemPage(request.Context(), request.PathValue("id"), beforeID, afterID, aroundID, limit)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, items)
}

func itemPageRequested(request *http.Request) bool {
	query := request.URL.Query()
	return query.Has("limit") || query.Has("before") || query.Has("after") || query.Has("around")
}

func itemCursorCount(cursors ...string) int {
	count := 0
	for _, cursor := range cursors {
		if cursor != "" {
			count++
		}
	}
	return count
}

func itemPageLimit(value string) (int, bool) {
	if value == "" {
		return itemPageSize, true
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 || limit > maximumItemPageSize {
		return 0, false
	}
	return limit, true
}

func (server *Server) cancelTurn(writer http.ResponseWriter, request *http.Request) {
	if err := server.sessions.Cancel(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) stopBackground(writer http.ResponseWriter, request *http.Request) {
	if err := server.bots.StopBackground(request.PathValue("id"), request.PathValue("jobId")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) answerTakeover(writer http.ResponseWriter, request *http.Request) {
	var body api.AnswerTakeoverRequest
	if !readJSON(writer, request, &body) {
		return
	}
	sessionID := request.PathValue("id")
	if err := server.sessions.AnswerTakeover(request.Context(), sessionID, request.PathValue("itemId"), body.Answer); err != nil {
		writeError(writer, err)
		return
	}
	server.bots.PublishBotOfSession(request.Context(), sessionID)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) sendMessage(writer http.ResponseWriter, request *http.Request) {
	var body api.SendMessageRequest
	if !readJSONLimit(writer, request, &body, 150<<20) {
		return
	}
	if server.fleet != nil {
		if err := server.fleet.RefuseWhileMoving(request.Context(), request.PathValue("id")); err != nil {
			writeError(writer, err)
			return
		}
	}
	message, err := server.sessions.SendMessage(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, message)
}

func (server *Server) serveInterface(writer http.ResponseWriter, request *http.Request) {
	path := strings.TrimPrefix(request.URL.Path, "/")
	if path != "" && fileExists(server.userInterface, path) {
		setAppFileHeaders(writer.Header(), path)
		http.ServeFileFS(writer, request, server.userInterface, path)
		return
	}
	if !fileExists(server.userInterface, "index.html") {
		http.Error(writer, "The web interface is not built. Run `make build`, or use `make dev`.", http.StatusNotFound)
		return
	}
	http.ServeFileFS(writer, request, server.userInterface, "index.html")
}

func setAppFileHeaders(headers http.Header, path string) {
	switch path {
	case "sw.js":
		headers.Set("Cache-Control", "no-cache")
	case "manifest.webmanifest":
		headers.Set("Cache-Control", "no-cache")
		headers.Set("Content-Type", "application/manifest+json")
	}
}

func fileExists(files fs.FS, path string) bool {
	info, err := fs.Stat(files, path)
	return err == nil && !info.IsDir()
}

func readJSON(writer http.ResponseWriter, request *http.Request, destination any) bool {
	return readJSONLimit(writer, request, destination, 1<<20)
}

func readJSONLimit(writer http.ResponseWriter, request *http.Request, destination any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, limit)).Decode(destination); err != nil {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: "invalid request body"})
		return false
	}
	return true
}

func writeJSON(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(body)
}

func writeError(writer http.ResponseWriter, err error) {
	if message, isProblem := problem.Message(err); isProblem {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: message, Code: api.ErrorCode(problem.Code(err))})
		return
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(writer, http.StatusNotFound, api.ErrorResponse{Error: "not found"})
	case errors.Is(err, session.ErrTurnRunning):
		writeJSON(writer, http.StatusConflict, api.ErrorResponse{Error: err.Error()})
	case errors.Is(err, session.ErrEmptyText):
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: err.Error()})
	default:
		writeJSON(writer, http.StatusInternalServerError, api.ErrorResponse{Error: err.Error()})
	}
}
