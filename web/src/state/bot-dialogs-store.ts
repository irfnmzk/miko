import { create } from "zustand";

import type { Bot } from "~/api/types";

interface BotDialogsState {
  renaming: Bot | null;
  deleting: Bot | null;
  settingsBotId: string | null;
}

export const useBotDialogsStore = create<BotDialogsState>(() => ({
  renaming: null,
  deleting: null,
  settingsBotId: null,
}));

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
