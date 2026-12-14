import { create } from "zustand";

export type SidebarView = "bots" | "build" | "hidden-bots";

function initialView(): SidebarView {
  const path = window.location.pathname;
  const buildPaths = ["/build/", "/sessions/", "/drafts/"];
  if (buildPaths.some((prefix) => path.startsWith(prefix))) return "build";
  return "bots";
}

export const useSidebarViewStore = create<{ view: SidebarView }>(() => ({ view: initialView() }));

export function showSidebarView(view: SidebarView) {
  useSidebarViewStore.setState({ view });
}
