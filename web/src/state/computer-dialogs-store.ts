import { create } from "zustand";

import type { StandaloneJoin } from "~/api/types";

interface ComputerDialogsState {
  creating: boolean;
  addingStandalone: boolean;
  join: StandaloneJoin | null;
  resizingId: string | null;
}

export const useComputerDialogsStore = create<ComputerDialogsState>(() => ({
  creating: false,
  addingStandalone: false,
  join: null,
  resizingId: null,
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
