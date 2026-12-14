import { create } from "zustand";

import type { Bot } from "~/api/types";

interface BotsState {
  bots: Bot[];
  botsLoaded: boolean;
}

export const useBotsStore = create<BotsState>(() => ({
  bots: [],
  botsLoaded: false,
}));

export function replaceBots(bots: Bot[]) {
  useBotsStore.setState({ bots, botsLoaded: true });
}

export function upsertBot(bot: Bot) {
  useBotsStore.setState((state) => {
    const exists = state.bots.some((existing) => existing.id === bot.id);
    if (!exists) return { bots: [...state.bots, bot] };
    return { bots: state.bots.map((existing) => (existing.id === bot.id ? bot : existing)) };
  });
}

export function removeBotFromStore(botId: string) {
  useBotsStore.setState((state) => ({ bots: state.bots.filter((bot) => bot.id !== botId) }));
}

export function useBotOfSession(sessionId: string): Bot | null {
  return useBotsStore((state) => state.bots.find((bot) => bot.sessionId === sessionId) ?? null);
}

export function useBot(botId: string): Bot | null {
  return useBotsStore((state) => state.bots.find((bot) => bot.id === botId) ?? null);
}
