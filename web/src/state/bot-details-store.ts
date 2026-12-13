import { create } from "zustand";

export type BotDetailsView = "main" | "settings";

export const useBotDetailsStore = create<{ open: boolean; view: BotDetailsView }>(() => ({
  open: false,
  view: "main",
}));

export function toggleBotDetails() {
  useBotDetailsStore.setState((state) => ({ open: !state.open, view: "main" }));
}

export function closeBotDetails() {
  useBotDetailsStore.setState({ open: false, view: "main" });
}

export function showBotDetailsView(view: BotDetailsView) {
  useBotDetailsStore.setState({ view });
}
