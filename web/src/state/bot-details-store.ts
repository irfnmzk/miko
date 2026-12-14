import { create } from "zustand";

export const useBotDetailsStore = create<{ open: boolean }>(() => ({
  open: false,
}));

export function toggleBotDetails() {
  useBotDetailsStore.setState((state) => ({ open: !state.open }));
}

export function closeBotDetails() {
  useBotDetailsStore.setState({ open: false });
}
