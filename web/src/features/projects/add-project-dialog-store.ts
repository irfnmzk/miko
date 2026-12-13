import { create } from "zustand";

interface AddProjectDialogState {
  open: boolean;
  session: number;
}

export const useAddProjectDialogStore = create<AddProjectDialogState>(() => ({
  open: false,
  session: 0,
}));

export function openAddProjectDialog() {
  useAddProjectDialogStore.setState((state) => ({ open: true, session: state.session + 1 }));
}

export function closeAddProjectDialog() {
  useAddProjectDialogStore.setState({ open: false });
}
