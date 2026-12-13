import { create } from "zustand";

import type { Terminal } from "~/api/types";

interface TerminalState {
  terminalsBySession: Record<string, Terminal[]>;
  openBySession: Record<string, boolean>;
  activeBySession: Record<string, string>;
  queuedInputByTerminal: Record<string, string>;
  pendingFocusBySession: Record<string, string>;
}

export const useTerminalStore = create<TerminalState>(() => ({
  terminalsBySession: {},
  openBySession: {},
  activeBySession: {},
  queuedInputByTerminal: {},
  pendingFocusBySession: {},
}));

const noTerminals: Terminal[] = [];

export function sessionTerminals(state: TerminalState, sessionId: string): Terminal[] {
  return state.terminalsBySession[sessionId] ?? noTerminals;
}

export function terminalsLoaded(state: TerminalState, sessionId: string): boolean {
  return sessionId in state.terminalsBySession;
}

export function activeTerminalId(state: TerminalState, sessionId: string): string {
  const terminals = sessionTerminals(state, sessionId);
  const active = state.activeBySession[sessionId];
  if (active && terminals.some((terminal) => terminal.id === active)) return active;
  return terminals[0]?.id ?? "";
}

function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  if (!(key in record)) return record;
  const copy = { ...record };
  delete copy[key];
  return copy;
}

function byCreation(left: Terminal, right: Terminal): number {
  return left.createdAt.localeCompare(right.createdAt);
}

export function replaceSessionTerminals(sessionId: string, terminals: Terminal[]) {
  useTerminalStore.setState((state) => ({
    terminalsBySession: {
      ...state.terminalsBySession,
      [sessionId]: terminals.toSorted(byCreation),
    },
  }));
}

export function upsertTerminal(terminal: Terminal) {
  useTerminalStore.setState((state) => {
    if (!terminalsLoaded(state, terminal.sessionId)) return state;
    const current = sessionTerminals(state, terminal.sessionId);
    const others = current.filter((existing) => existing.id !== terminal.id);
    return {
      terminalsBySession: {
        ...state.terminalsBySession,
        [terminal.sessionId]: [...others, terminal].toSorted(byCreation),
      },
    };
  });
}

export function removeTerminal(terminal: Terminal) {
  useTerminalStore.setState((state) => {
    const current = sessionTerminals(state, terminal.sessionId);
    return {
      terminalsBySession: {
        ...state.terminalsBySession,
        [terminal.sessionId]: current.filter((existing) => existing.id !== terminal.id),
      },
      queuedInputByTerminal: withoutKey(state.queuedInputByTerminal, terminal.id),
    };
  });
}

export function setTerminalDrawerOpen(sessionId: string, open: boolean) {
  useTerminalStore.setState((state) => ({
    openBySession: { ...state.openBySession, [sessionId]: open },
  }));
}

export function setActiveTerminal(sessionId: string, terminalId: string) {
  useTerminalStore.setState((state) => ({
    activeBySession: { ...state.activeBySession, [sessionId]: terminalId },
  }));
}

export function queueTerminalInput(terminalId: string, text: string) {
  useTerminalStore.setState((state) => ({
    queuedInputByTerminal: {
      ...state.queuedInputByTerminal,
      [terminalId]: (state.queuedInputByTerminal[terminalId] ?? "") + text,
    },
  }));
}

export function takeQueuedTerminalInput(terminalId: string): string {
  const queued = useTerminalStore.getState().queuedInputByTerminal[terminalId] ?? "";
  if (queued.length === 0) return "";
  useTerminalStore.setState((state) => ({
    queuedInputByTerminal: withoutKey(state.queuedInputByTerminal, terminalId),
  }));
  return queued;
}

export function requestTerminalFocus(sessionId: string, terminalId: string) {
  useTerminalStore.setState((state) => ({
    pendingFocusBySession: { ...state.pendingFocusBySession, [sessionId]: terminalId },
  }));
}

export function clearTerminalFocusRequest(sessionId: string) {
  useTerminalStore.setState((state) => ({
    pendingFocusBySession: withoutKey(state.pendingFocusBySession, sessionId),
  }));
}
