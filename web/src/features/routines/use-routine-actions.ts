import { useState } from "react";

import { deleteRoutine, describeError, runRoutineNow, setRoutinePaused } from "~/api/client";
import type { Routine } from "~/api/types";

export function useRoutineActions(routine: Routine) {
  const [error, setError] = useState<string | null>(null);

  async function attempt(action: () => Promise<void>, failure: string) {
    setError(null);
    try {
      await action();
    } catch (cause) {
      setError(describeError(cause, failure));
    }
  }

  return {
    error,
    togglePaused: () =>
      attempt(() => setRoutinePaused(routine.id, !routine.paused), "Could not change the routine."),
    runNow: () => attempt(() => runRoutineNow(routine.id), "Could not start the routine."),
    remove: () => attempt(() => deleteRoutine(routine.id), "Could not delete the routine."),
  };
}
