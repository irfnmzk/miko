import { create } from "zustand";

import type { Computer } from "~/api/types";

interface ComputersState {
  computers: Computer[];
}

export const useComputersStore = create<ComputersState>(() => ({
  computers: [],
}));

export function replaceComputers(computers: Computer[]) {
  useComputersStore.setState({ computers });
}
