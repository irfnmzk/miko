import { create } from "zustand";

import type { Secret } from "~/api/types";

interface VaultDialogsState {
  adding: boolean;
  editing: Secret | null;
  deleting: Secret | null;
}

export const useVaultDialogsStore = create<VaultDialogsState>(() => ({
  adding: false,
  editing: null,
  deleting: null,
}));

export function showAddSecret(adding: boolean) {
  useVaultDialogsStore.setState({ adding, editing: null });
}

export function showEditSecret(editing: Secret | null) {
  useVaultDialogsStore.setState({ editing, adding: false });
}

export function showDeleteSecret(deleting: Secret | null) {
  useVaultDialogsStore.setState({ deleting });
}
