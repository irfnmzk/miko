import { create } from "zustand";

import type { DiffScope } from "~/api/types";

export type DiffLayout = "stacked" | "split";

export interface DiffRevealRequest {
  path: string;
  requestId: number;
  pending: boolean;
}

interface DiffPanelState {
  openBySession: Record<string, boolean>;
  scopeBySession: Record<string, DiffScope>;
  revealBySession: Record<string, DiffRevealRequest>;
  layout: DiffLayout;
  wordWrap: boolean;
}

export const useDiffPanelStore = create<DiffPanelState>(() => ({
  openBySession: {},
  scopeBySession: {},
  revealBySession: {},
  layout: "stacked",
  wordWrap: false,
}));

export function setDiffPanelOpen(sessionId: string, open: boolean) {
  useDiffPanelStore.setState((state) => ({
    openBySession: { ...state.openBySession, [sessionId]: open },
  }));
}

export function toggleDiffPanel(sessionId: string) {
  const open = useDiffPanelStore.getState().openBySession[sessionId] ?? false;
  setDiffPanelOpen(sessionId, !open);
}

export function selectDiffScope(sessionId: string, scope: DiffScope) {
  useDiffPanelStore.setState((state) => ({
    scopeBySession: { ...state.scopeBySession, [sessionId]: scope },
  }));
}

export function openDiffAtPath(sessionId: string, path: string) {
  useDiffPanelStore.setState((state) => {
    const previous = state.revealBySession[sessionId]?.requestId ?? 0;
    return {
      openBySession: { ...state.openBySession, [sessionId]: true },
      revealBySession: {
        ...state.revealBySession,
        [sessionId]: { path, requestId: previous + 1, pending: true },
      },
    };
  });
}

export function setDiffLayout(layout: DiffLayout) {
  useDiffPanelStore.setState({ layout });
}

export function setDiffWordWrap(wordWrap: boolean) {
  useDiffPanelStore.setState({ wordWrap });
}

export function finishDiffReveal(sessionId: string) {
  useDiffPanelStore.setState((state) => {
    const request = state.revealBySession[sessionId];
    if (request === undefined || !request.pending) return {};
    return {
      revealBySession: { ...state.revealBySession, [sessionId]: { ...request, pending: false } },
    };
  });
}
