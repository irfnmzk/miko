import { useEffect, useState } from "react";

import type { Routine, Watcher } from "~/api/types";

import { describeError } from "@/api/connection";
import {
  deleteRoutine,
  deleteWatcher,
  listRoutines,
  listWatchers,
  runRoutineNow,
  setRoutinePaused,
  setWatcherPaused,
} from "@/api/endpoints";
import { replaceRoutines, replaceWatchers } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { confirm } from "@/ui/dialog";
import { useConnection } from "@/workspaces/server-context";

const noRoutines: Routine[] = [];
const noWatchers: Watcher[] = [];

export function useBotRoutines(botId: string) {
  const connection = useConnection();
  const routines = useLive((live) => live.routinesByBot[botId] ?? noRoutines);
  const watchers = useLive((live) => live.watchersByBot[botId] ?? noWatchers);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let current = true;
    Promise.all([listRoutines(connection, botId), listWatchers(connection, botId)])
      .then(([loadedRoutines, loadedWatchers]) => {
        if (!current) return;
        replaceRoutines(connection.server, botId, loadedRoutines);
        replaceWatchers(connection.server, botId, loadedWatchers);
        setLoaded(true);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't load the routines."));
      });
    return () => {
      current = false;
    };
  }, [connection, botId]);

  async function run(action: () => Promise<void>, fallback: string) {
    setError("");
    try {
      await action();
    } catch (failure) {
      setError(describeError(failure, fallback));
    }
  }

  function askToDelete(name: string, action: () => Promise<void>) {
    confirm({
      title: `Delete ${name}?`,
      message: "The bot stops doing it. You can ask it to set it up again.",
      confirmText: "Delete",
      destructive: true,
      onConfirm: () => void run(action, "Couldn't delete it."),
    });
  }

  return {
    routines,
    watchers,
    loaded,
    error,
    toggleRoutine: (routine: Routine) =>
      void run(
        () => setRoutinePaused(connection, routine.id, !routine.paused),
        "Couldn't change the routine.",
      ),
    runRoutine: (routine: Routine) =>
      void run(() => runRoutineNow(connection, routine.id), "Couldn't start the routine."),
    deleteRoutine: (routine: Routine) =>
      askToDelete(routine.name, () => deleteRoutine(connection, routine.id)),
    toggleWatcher: (watcher: Watcher) =>
      void run(
        () => setWatcherPaused(connection, watcher.id, !watcher.paused),
        "Couldn't change the watcher.",
      ),
    deleteWatcher: (watcher: Watcher) =>
      askToDelete(watcher.name, () => deleteWatcher(connection, watcher.id)),
  };
}
