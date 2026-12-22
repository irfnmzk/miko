package server

import (
	"context"
	"net/http"

	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

type ownerCheck func(ctx context.Context, id string) error

func (server *Server) guarded(check ownerCheck, handler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if _, signedIn := member.Current(request.Context()); !signedIn {
			handler(writer, request)
			return
		}
		if err := check(request.Context(), request.PathValue("id")); err != nil {
			writeError(writer, err)
			return
		}
		handler(writer, request)
	}
}

func ownerOnly(handler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if err := member.RequireOwner(request.Context()); err != nil {
			writeError(writer, err)
			return
		}
		handler(writer, request)
	}
}

func (server *Server) ownBot(ctx context.Context, botID string) error {
	return server.bots.RequireOwnBot(ctx, botID)
}

func (server *Server) visibleBot(ctx context.Context, botID string) error {
	audience, err := server.store.BotAudience(ctx, botID)
	if err != nil {
		return err
	}
	viewerID := member.CurrentID(ctx)
	for _, memberID := range audience {
		if memberID == viewerID {
			return nil
		}
	}
	return store.ErrNotFound
}

func (server *Server) visibleSession(ctx context.Context, sessionID string) error {
	audience, err := server.store.SessionAudience(ctx, sessionID)
	if err != nil {
		return err
	}
	viewerID := member.CurrentID(ctx)
	for _, memberID := range audience {
		if memberID == viewerID {
			return nil
		}
	}
	if _, err := server.store.Session(ctx, sessionID); err != nil {
		return err
	}
	return store.ErrNotFound
}

func (server *Server) ownSession(ctx context.Context, sessionID string) error {
	session, err := server.store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	return server.ownBot(ctx, session.BotID)
}

func (server *Server) ownRoutine(ctx context.Context, routineID string) error {
	routine, err := server.store.Routine(ctx, routineID)
	if err != nil {
		return err
	}
	return server.ownBot(ctx, routine.BotID)
}

func (server *Server) ownWatcher(ctx context.Context, watcherID string) error {
	watcher, err := server.store.Watcher(ctx, watcherID)
	if err != nil {
		return err
	}
	return server.ownBot(ctx, watcher.BotID)
}

func (server *Server) visibleTask(ctx context.Context, taskID string) error {
	task, err := server.store.BotTask(ctx, taskID)
	if err != nil {
		return err
	}
	return server.visibleBot(ctx, task.BotID)
}

func (server *Server) ownTask(ctx context.Context, taskID string) error {
	task, err := server.store.BotTask(ctx, taskID)
	if err != nil {
		return err
	}
	return server.ownBot(ctx, task.BotID)
}
