import { create } from "zustand";

import type { Vault } from "~/api/types";

interface VaultState {
  vault: Vault;
}

export const useVaultStore = create<VaultState>(() => ({
  vault: { secrets: [], bots: [], activity: [], hasOlderActivity: false },
}));

export function replaceVault(vault: Vault) {
  useVaultStore.setState({ vault });
}

export function markBotAlwaysAllow(botId: string, alwaysAllow: boolean) {
  useVaultStore.setState((state) => {
    const others = state.vault.bots.filter((access) => access.botId !== botId);
    return { vault: { ...state.vault, bots: [...others, { botId, alwaysAllow }] } };
  });
}

export function useBotAlwaysAllow(botId: string): boolean {
  return useVaultStore(
    (state) => state.vault.bots.find((access) => access.botId === botId)?.alwaysAllow ?? false,
  );
}
