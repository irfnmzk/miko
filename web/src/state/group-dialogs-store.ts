import { create } from "zustand";

import type { Group } from "~/api/types";

interface GroupDialogsState {
  renaming: Group | null;
  deleting: Group | null;
  leaving: Group | null;
}

export const useGroupDialogsStore = create<GroupDialogsState>(() => ({
  renaming: null,
  deleting: null,
  leaving: null,
}));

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

export function openLeaveGroupDialog(group: Group) {
  useGroupDialogsStore.setState({ leaving: group });
}

export function closeLeaveGroupDialog() {
  useGroupDialogsStore.setState({ leaving: null });
}
