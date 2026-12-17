import { create } from "zustand";

const wideScreenQuery = "(min-width: 768px)";

export function opensByDefault(matchMedia: ((query: string) => { matches: boolean }) | undefined) {
  return matchMedia !== undefined && matchMedia(wideScreenQuery).matches;
}

export const useBotDetailsStore = create<{ open: boolean }>(() => ({
  open: opensByDefault(globalThis.matchMedia?.bind(globalThis)),
}));

export function toggleBotDetails() {
  useBotDetailsStore.setState((state) => ({ open: !state.open }));
}

export function closeBotDetails() {
  useBotDetailsStore.setState({ open: false });
}

export function openBotDetails() {
  useBotDetailsStore.setState({ open: true });
}
