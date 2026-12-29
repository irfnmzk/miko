import { useEffect, useMemo, useRef, useState } from "react";

import { describeError } from "@/api/connection";
import { listTasks } from "@/api/endpoints";
import { emptyWorkspace, replaceTasks, useLiveStore } from "@/live/live-store";
import { splitEntries, taskEntries, type TaskListSource } from "@/tasks/task-list-rows";
import { type Workspace, useWorkspacesStore } from "@/workspaces/workspaces-store";

function sameTaskSources(
  previous: readonly TaskListSource[],
  next: readonly TaskListSource[],
): boolean {
  return (
    previous.length === next.length &&
    previous.every((source, index) => {
      const candidate = next[index];
      return (
        candidate !== undefined &&
        source.bots === candidate.bots &&
        source.tasksByBot === candidate.tasksByBot
      );
    })
  );
}

function taskSourceSelector(workspaces: Workspace[]) {
  let selected: TaskListSource[] = [];
  return (state: ReturnType<typeof useLiveStore.getState>) => {
    const next = workspaces.map(({ server }) => {
      const live = state.byServer[server] ?? emptyWorkspace;
      return { bots: live.bots, tasksByBot: live.tasksByBot };
    });
    if (sameTaskSources(selected, next)) return selected;
    selected = next;
    return selected;
  };
}

export function useAllTasks() {
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const connections = useWorkspacesStore((state) => state.connections);
  const selectTaskSources = useMemo(() => taskSourceSelector(workspaces), [workspaces]);
  const sources = useLiveStore(selectTaskSources);
  const requested = useRef(new Set<string>());
  const [pending, setPending] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    for (const [index, workspace] of workspaces.entries()) {
      const connection = connections[workspace.server];
      const source = sources[index];
      if (connection === undefined || source === undefined) continue;
      for (const bot of source.bots) {
        const key = `${connection.server}-${bot.id}`;
        if (requested.current.has(key)) continue;
        requested.current.add(key);
        setPending((count) => count + 1);
        listTasks(connection, bot.id)
          .then((tasks) => replaceTasks(connection.server, bot.id, tasks))
          .catch((failure: unknown) => setError(describeError(failure, "Couldn't load tasks.")))
          .finally(() => setPending((count) => count - 1));
      }
    }
  }, [connections, sources, workspaces]);

  const lists = useMemo(
    () => splitEntries(taskEntries(workspaces, sources)),
    [workspaces, sources],
  );

  return { ...lists, loading: pending > 0, error };
}
