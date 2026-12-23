import { useEffect, useState } from "react";

import type { Task } from "~/api/types";

import { describeError } from "@/api/connection";
import { listTasks } from "@/api/endpoints";
import { replaceTasks } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

const noTasks: Task[] = [];

export function useTasks(botId: string) {
  const connection = useConnection();
  const tasks = useLive((live) => live.tasksByBot[botId] ?? noTasks);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let current = true;
    listTasks(connection, botId)
      .then((found) => {
        if (!current) return;
        replaceTasks(connection.server, botId, found);
        setLoaded(true);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't load the tasks."));
      });
    return () => {
      current = false;
    };
  }, [connection, botId]);

  return { tasks, loaded, error };
}
