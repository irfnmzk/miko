import { create } from "zustand";

import type { Message, Session } from "~/api/types";

export interface SessionsState {
  sessions: Session[];
  sessionsLoaded: boolean;
  messagesBySession: Record<string, Message[]>;
  streamingTextBySession: Record<string, string>;
  errorBySession: Record<string, string>;
}

export const useSessionsStore = create<SessionsState>(() => ({
  sessions: [],
  sessionsLoaded: false,
  messagesBySession: {},
  streamingTextBySession: {},
  errorBySession: {},
}));

function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  if (!(key in record)) return record;
  const copy = { ...record };
  delete copy[key];
  return copy;
}

export function replaceSessions(sessions: Session[]) {
  useSessionsStore.setState({ sessions, sessionsLoaded: true });
}

export function upsertSession(session: Session) {
  useSessionsStore.setState((state) => {
    const exists = state.sessions.some((existing) => existing.id === session.id);
    if (!exists) return { sessions: [session, ...state.sessions] };
    return {
      sessions: state.sessions.map((existing) => (existing.id === session.id ? session : existing)),
    };
  });
}

export function detachSessionsFromProject(projectId: string) {
  useSessionsStore.setState((state) => ({
    sessions: state.sessions.map((session) =>
      session.projectId === projectId ? { ...session, projectId: "" } : session,
    ),
  }));
}

export function replaceMessages(sessionId: string, messages: Message[]) {
  useSessionsStore.setState((state) => ({
    messagesBySession: { ...state.messagesBySession, [sessionId]: messages },
  }));
}

export function addMessage(message: Message) {
  useSessionsStore.setState((state) => {
    const existing = state.messagesBySession[message.sessionId] ?? [];
    if (existing.some((known) => known.id === message.id)) return {};
    return {
      messagesBySession: {
        ...state.messagesBySession,
        [message.sessionId]: [...existing, message],
      },
    };
  });
}

export function appendStreamingText(sessionId: string, text: string) {
  useSessionsStore.setState((state) => ({
    streamingTextBySession: {
      ...state.streamingTextBySession,
      [sessionId]: (state.streamingTextBySession[sessionId] ?? "") + text,
    },
  }));
}

export function clearStreamingText(sessionId: string) {
  useSessionsStore.setState((state) => ({
    streamingTextBySession: withoutKey(state.streamingTextBySession, sessionId),
  }));
}

export function setSessionError(sessionId: string, error: string) {
  useSessionsStore.setState((state) => ({
    errorBySession: { ...state.errorBySession, [sessionId]: error },
  }));
}

export function clearSessionError(sessionId: string) {
  useSessionsStore.setState((state) => ({
    errorBySession: withoutKey(state.errorBySession, sessionId),
  }));
}

export function loadedMessageSessionIds(): string[] {
  return Object.keys(useSessionsStore.getState().messagesBySession);
}
