import { create } from "zustand";

export interface ExpandedPage {
  readonly sessionId: string;
  readonly file: string;
  readonly title: string | null;
  readonly version: string;
}

interface PageDialogState {
  page: ExpandedPage | null;
}

export const usePageDialogStore = create<PageDialogState>(() => ({ page: null }));

export function openPageDialog(page: ExpandedPage) {
  usePageDialogStore.setState({ page });
}

export function closePageDialog() {
  usePageDialogStore.setState({ page: null });
}
