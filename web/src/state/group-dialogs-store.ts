import { create } from "zustand";

import type { Group } from "~/api/types";

interface GroupDialogsState {
  creating: boolean;
  createSession: number;
  renaming: Group | null;
  deleting: Group | null;
}

export const useGroupDialogsStore = create<GroupDialogsState>(() => ({
  creating: false,
  createSession: 0,
  renaming: null,
  deleting: null,
}));

export function openCreateGroupDialog() {
  useGroupDialogsStore.setState((state) => ({
    creating: true,
    createSession: state.createSession + 1,
  }));
}

export function closeCreateGroupDialog() {
  useGroupDialogsStore.setState({ creating: false });
}

export function openRenameGroupDialog(group: Group) {
  useGroupDialogsStore.setState({ renaming: group });
}

export function closeRenameGroupDialog() {
  useGroupDialogsStore.setState({ renaming: null });
}

export function openDeleteGroupDialog(group: Group) {
  useGroupDialogsStore.setState({ deleting: group });
}

export function closeDeleteGroupDialog() {
  useGroupDialogsStore.setState({ deleting: null });
}
