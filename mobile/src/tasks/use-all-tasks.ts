import { useEffect, useMemo, useRef, useState } from "react";

import { describeError } from "@/api/connection";
import { listTasks } from "@/api/endpoints";
import { replaceTasks, useLiveStore } from "@/live/live-store";
import { splitEntries, taskEntries } from "@/tasks/task-list-rows";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

export function useAllTasks() {
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const connections = useWorkspacesStore((state) => state.connections);
  const byServer = useLiveStore((state) => state.byServer);
  const requested = useRef(new Set<string>());
  const [pending, setPending] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    for (const connection of Object.values(connections)) {
      for (const bot of byServer[connection.server]?.bots ?? []) {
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
  }, [connections, byServer]);

  const lists = useMemo(
    () => splitEntries(taskEntries(workspaces, byServer)),
    [workspaces, byServer],
  );

  return { ...lists, loading: pending > 0, error };
}
