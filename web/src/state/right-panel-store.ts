import { create } from "zustand";

export type RightPanelTab = "diff" | "files";

export interface FileOpenRequest {
  path: string;
  revealId: number;
}

interface RightPanelState {
  openBySession: Record<string, boolean>;
  tabBySession: Record<string, RightPanelTab>;
  fileBySession: Record<string, FileOpenRequest>;
}

export const useRightPanelStore = create<RightPanelState>(() => ({
  openBySession: {},
  tabBySession: {},
  fileBySession: {},
}));

export function rightPanelTab(state: RightPanelState, sessionId: string): RightPanelTab {
  return state.tabBySession[sessionId] ?? "diff";
}

export function showRightPanelTab(sessionId: string, tab: RightPanelTab) {
  useRightPanelStore.setState((state) => ({
    openBySession: { ...state.openBySession, [sessionId]: true },
    tabBySession: { ...state.tabBySession, [sessionId]: tab },
  }));
}

export function closeRightPanel(sessionId: string) {
  useRightPanelStore.setState((state) => ({
    openBySession: { ...state.openBySession, [sessionId]: false },
  }));
}

export function toggleRightPanelTab(sessionId: string, tab: RightPanelTab) {
  const state = useRightPanelStore.getState();
  const showing =
    state.openBySession[sessionId] === true && rightPanelTab(state, sessionId) === tab;
  if (showing) closeRightPanel(sessionId);
  else showRightPanelTab(sessionId, tab);
}

export function openFileInPanel(sessionId: string, path: string) {
  useRightPanelStore.setState((state) => {
    const previous = state.fileBySession[sessionId]?.revealId ?? 0;
    return {
      openBySession: { ...state.openBySession, [sessionId]: true },
      tabBySession: { ...state.tabBySession, [sessionId]: "files" },
      fileBySession: { ...state.fileBySession, [sessionId]: { path, revealId: previous + 1 } },
    };
  });
}
