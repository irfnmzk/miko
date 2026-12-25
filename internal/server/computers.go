package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/member"
)

func (server *Server) listMachines(writer http.ResponseWriter, request *http.Request) {
	machines, err := server.fleet.Machines(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, machines)
}

func (server *Server) machineAccess(writer http.ResponseWriter, request *http.Request) {
	access, err := server.fleet.Access()
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, access)
}

func (server *Server) scanMachine(writer http.ResponseWriter, request *http.Request) {
	var body api.ScanMachineRequest
	if !readJSON(writer, request, &body) {
		return
	}
	scanned, err := server.fleet.Scan(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, scanned)
}

func (server *Server) addMachine(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateMachineRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.fleet.CreateMachine(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) removeMachine(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.DeleteMachine(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) checkMachine(writer http.ResponseWriter, request *http.Request) {
	check, err := server.fleet.CheckMachine(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, check)
}

func (server *Server) removeUnusedImages(writer http.ResponseWriter, request *http.Request) {
	removed, err := server.fleet.RemoveUnusedImages(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, api.RemovedImages{Removed: removed})
}

func (server *Server) listComputers(writer http.ResponseWriter, request *http.Request) {
	computers, err := server.fleet.Computers(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, computers)
}

func (server *Server) addComputer(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateComputerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.fleet.CreateComputer(request.Context(), fleet.NewComputer{OwnerID: member.CurrentID(request.Context()), Name: body.Name, MachineID: body.MachineID, CPUs: body.CPUs, MemoryMB: body.MemoryMB}, func(string) {})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) updateComputer(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateComputerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	updated, err := server.fleet.Resize(request.Context(), request.PathValue("id"), body.CPUs, body.MemoryMB)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (server *Server) renameComputer(writer http.ResponseWriter, request *http.Request) {
	var body api.RenameComputerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	updated, err := server.fleet.RenamePC(request.Context(), request.PathValue("id"), body.Name)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (server *Server) removeComputer(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	options := fleet.DeleteOptions{StopBots: query.Get("stopBots") == "true", Force: query.Get("force") == "true"}
	if err := server.fleet.DeleteComputer(request.Context(), request.PathValue("id"), options); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) moveBot(writer http.ResponseWriter, request *http.Request) {
	var body api.MoveBotRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.fleet.Move(request.Context(), request.PathValue("id"), body.ComputerID); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusAccepted)
}

func (server *Server) releaseComputer(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.Release(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) dismissMove(writer http.ResponseWriter, request *http.Request) {
	server.fleet.DismissMove(request.Context(), request.PathValue("id"))
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) setupStatus(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.setup.Status(request.Context()))
}

func (server *Server) currentUsage(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.usage.Current(request.Context(), request.URL.Query().Get("fresh") == "1"))
}

func (server *Server) approveComputerRequest(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.Approve(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusAccepted)
}

func (server *Server) rejectComputerCard(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.RejectCard(request.Context(), request.PathValue("itemId")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) rejectComputerRequest(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.Reject(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
