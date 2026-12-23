import { create } from "zustand";

export interface ConfirmRequest {
  title: string;
  message?: string;
  confirmText: string;
  destructive?: boolean;
  onConfirm: () => void;
}

export const useDialogStore = create<{ request: ConfirmRequest | null }>(() => ({
  request: null,
}));

export function closeDialog(): void {
  useDialogStore.setState({ request: null });
}
