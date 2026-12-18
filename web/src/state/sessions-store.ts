import { create } from "zustand";

import type { Item, Session } from "~/api/types";

export interface SessionsState {
  sessions: Session[];
  botSessions: Record<string, Session>;
  sessionsLoaded: boolean;
  itemsBySession: Record<string, Item[]>;
  fullyLoaded: Record<string, true>;
  errorBySession: Record<string, string>;
}

export const useSessionsStore = create<SessionsState>(() => ({
  sessions: [],
  botSessions: {},
  sessionsLoaded: false,
  itemsBySession: {},
  fullyLoaded: {},
  errorBySession: {},
}));

function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  if (!(key in record)) return record;
  const copy = { ...record };
  delete copy[key];
  return copy;
}

export function isBotSession(session: Session): boolean {
  return session.location === "bot" || session.location === "group";
}

export function replaceSessions(sessions: Session[]) {
  const listed = sessions.filter((session) => !isBotSession(session));
  const botSessions = Object.fromEntries(
    sessions.filter(isBotSession).map((session) => [session.id, session]),
  );
  useSessionsStore.setState({ sessions: listed, botSessions, sessionsLoaded: true });
}

function upsertBotSession(session: Session) {
  useSessionsStore.setState((state) => ({
    botSessions: { ...state.botSessions, [session.id]: session },
  }));
}

export function upsertSession(session: Session) {
  if (isBotSession(session)) {
    upsertBotSession(session);
    return;
  }
  useSessionsStore.setState((state) => {
    const exists = state.sessions.some((existing) => existing.id === session.id);
    if (!exists) return { sessions: [session, ...state.sessions] };
    return {
      sessions: state.sessions.map((existing) => (existing.id === session.id ? session : existing)),
    };
  });
}

export function replaceItems(sessionId: string, items: Item[]) {
  useSessionsStore.setState((state) => ({
    itemsBySession: { ...state.itemsBySession, [sessionId]: items },
    fullyLoaded: { ...state.fullyLoaded, [sessionId]: true },
  }));
}

export function isFullyLoaded(sessionId: string): boolean {
  return useSessionsStore.getState().fullyLoaded[sessionId] === true;
}

function withItem(items: Item[], item: Item): Item[] {
  const index = items.findIndex((known) => known.id === item.id);
  if (index === -1) return [...items, item];
  return items.map((known) => (known.id === item.id ? item : known));
}

export function upsertItem(item: Item) {
  useSessionsStore.setState((state) => ({
    itemsBySession: {
      ...state.itemsBySession,
      [item.sessionId]: withItem(state.itemsBySession[item.sessionId] ?? [], item),
    },
  }));
}

export function appendItemText(sessionId: string, itemId: string, text: string) {
  useSessionsStore.setState((state) => {
    const items = state.itemsBySession[sessionId];
    const target = items?.find((item) => item.id === itemId);
    if (items === undefined || target === undefined) return {};
    const updated = { ...target, text: target.text + text };
    return {
      itemsBySession: { ...state.itemsBySession, [sessionId]: withItem(items, updated) },
    };
  });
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

export function loadedItemSessionIds(): string[] {
  return Object.keys(useSessionsStore.getState().itemsBySession);
}
