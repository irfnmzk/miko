import { create } from "zustand";

export type SidebarView = "bots" | "sessions" | "hidden-bots";

function initialView(): SidebarView {
  const path = window.location.pathname;
  if (path.startsWith("/sessions/") || path.startsWith("/drafts/")) return "sessions";
  return "bots";
}

export const useSidebarViewStore = create<{ view: SidebarView }>(() => ({ view: initialView() }));

export function showSidebarView(view: SidebarView) {
  useSidebarViewStore.setState({ view });
}
