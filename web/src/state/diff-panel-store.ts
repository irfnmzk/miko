import { create } from "zustand";

import type { DiffScope } from "~/api/types";
import { showRightPanelTab } from "~/state/right-panel-store";

export type DiffLayout = "stacked" | "split";

export interface DiffRevealRequest {
  path: string;
  requestId: number;
  pending: boolean;
}

interface DiffPanelState {
  scopeBySession: Record<string, DiffScope>;
  revealBySession: Record<string, DiffRevealRequest>;
  layout: DiffLayout;
  wordWrap: boolean;
}

export const useDiffPanelStore = create<DiffPanelState>(() => ({
  scopeBySession: {},
  revealBySession: {},
  layout: "stacked",
  wordWrap: false,
}));

export function selectDiffScope(sessionId: string, scope: DiffScope) {
  useDiffPanelStore.setState((state) => ({
    scopeBySession: { ...state.scopeBySession, [sessionId]: scope },
  }));
}

export function openDiffAtPath(sessionId: string, path: string) {
  showRightPanelTab(sessionId, "diff");
  useDiffPanelStore.setState((state) => {
    const previous = state.revealBySession[sessionId]?.requestId ?? 0;
    return {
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
