import { useEffect } from "react";

import { listRoutines } from "~/api/client";
import type { Routine } from "~/api/types";
import { replaceRoutines, useRoutinesStore } from "~/state/routines-store";

export function useBotRoutines(botId: string): Routine[] | null {
  const routines = useRoutinesStore((state) => state.routinesByBot[botId]) ?? null;

  useEffect(() => {
    let current = true;
    listRoutines(botId)
      .then((loaded) => {
        if (current) replaceRoutines(botId, loaded);
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [botId]);

  return routines;
}
