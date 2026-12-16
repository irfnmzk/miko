import { create } from "zustand";

import type { Computer, Machine } from "~/api/types";

interface ComputersState {
  machines: Machine[];
  computers: Computer[];
}

export const useComputersStore = create<ComputersState>(() => ({
  machines: [],
  computers: [],
}));

export function replaceComputers(machines: Machine[], computers: Computer[]) {
  useComputersStore.setState({ machines, computers });
}
