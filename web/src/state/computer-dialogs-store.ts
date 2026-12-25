import { create } from "zustand";

import type { ImageUpdate, StandaloneJoin } from "~/api/types";

export interface ShownImageUpdate {
  name: string;
  update: ImageUpdate;
}

interface ComputerDialogsState {
  creating: boolean;
  addingStandalone: boolean;
  join: StandaloneJoin | null;
  resizingId: string | null;
  renamingId: string | null;
  deletingId: string | null;
  imageUpdate: ShownImageUpdate | null;
}

export const useComputerDialogsStore = create<ComputerDialogsState>(() => ({
  creating: false,
  addingStandalone: false,
  join: null,
  resizingId: null,
  renamingId: null,
  deletingId: null,
  imageUpdate: null,
}));

export function showNewComputer(creating: boolean) {
  useComputerDialogsStore.setState({ creating });
}

export function showAddStandalone(addingStandalone: boolean) {
  useComputerDialogsStore.setState({ addingStandalone, join: null });
}

export function showJoin(join: StandaloneJoin | null) {
  useComputerDialogsStore.setState({ join, addingStandalone: join !== null });
}

export function showResize(resizingId: string | null) {
  useComputerDialogsStore.setState({ resizingId });
}

export function showRenamePC(renamingId: string | null) {
  useComputerDialogsStore.setState({ renamingId });
}

export function showDeleteComputer(deletingId: string | null) {
  useComputerDialogsStore.setState({ deletingId });
}

export function showImageUpdate(imageUpdate: ShownImageUpdate | null) {
  useComputerDialogsStore.setState({ imageUpdate });
}
