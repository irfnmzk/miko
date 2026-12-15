import { create } from "zustand";

export type SidebarView = "bots" | "hidden-bots";

export const useSidebarViewStore = create<{ view: SidebarView }>(() => ({ view: "bots" }));

export function showSidebarView(view: SidebarView) {
  useSidebarViewStore.setState({ view });
}
