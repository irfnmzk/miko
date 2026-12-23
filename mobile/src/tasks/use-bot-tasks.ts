import { useEffect } from "react";

import { listTasks } from "@/api/endpoints";
import { replaceTasks } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

export function useBotTasksLoaded(botId: string): void {
  const connection = useConnection();
  const loaded = useLive((live) => live.tasksByBot[botId] !== undefined);

  useEffect(() => {
    if (loaded || botId === "") return;
    listTasks(connection, botId)
      .then((tasks) => replaceTasks(connection.server, botId, tasks))
      .catch(() => undefined);
  }, [connection, botId, loaded]);
}
