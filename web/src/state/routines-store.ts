import { create } from "zustand";

import type { Routine } from "~/api/types";

interface RoutinesState {
  routinesByBot: Record<string, Routine[]>;
}

export const useRoutinesStore = create<RoutinesState>(() => ({
  routinesByBot: {},
}));

export function replaceRoutines(botId: string, routines: Routine[]) {
  useRoutinesStore.setState((state) => ({
    routinesByBot: { ...state.routinesByBot, [botId]: routines },
  }));
}
