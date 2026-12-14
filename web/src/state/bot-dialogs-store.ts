import { create } from "zustand";

import type { Bot } from "~/api/types";

interface BotDialogsState {
  creating: boolean;
  createSession: number;
  renaming: Bot | null;
  deleting: Bot | null;
  settingsBotId: string | null;
}

export const useBotDialogsStore = create<BotDialogsState>(() => ({
  creating: false,
  createSession: 0,
  renaming: null,
  deleting: null,
  settingsBotId: null,
}));

export function openCreateBotDialog() {
  useBotDialogsStore.setState((state) => ({
    creating: true,
    createSession: state.createSession + 1,
  }));
}

export function closeCreateBotDialog() {
  useBotDialogsStore.setState({ creating: false });
}

export function openRenameBotDialog(bot: Bot) {
  useBotDialogsStore.setState({ renaming: bot });
}

export function closeRenameBotDialog() {
  useBotDialogsStore.setState({ renaming: null });
}

export function openDeleteBotDialog(bot: Bot) {
  useBotDialogsStore.setState({ deleting: bot });
}

export function closeDeleteBotDialog() {
  useBotDialogsStore.setState({ deleting: null });
}

export function openBotSettingsDialog(botId: string) {
  useBotDialogsStore.setState({ settingsBotId: botId });
}

export function closeBotSettingsDialog() {
  useBotDialogsStore.setState({ settingsBotId: null });
}
