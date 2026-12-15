import { create } from "zustand";

interface NewChatState {
  botRequests: number;
}

export const useNewChatStore = create<NewChatState>(() => ({
  botRequests: 0,
}));

export function startNewBot() {
  useNewChatStore.setState((state) => ({ botRequests: state.botRequests + 1 }));
}
