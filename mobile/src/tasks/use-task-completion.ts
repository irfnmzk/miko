import { useState } from "react";

import { describeError, type Connection } from "@/api/connection";
import { markTaskDone, markTaskNotDone } from "@/tasks/save-task-completion";
import type { Task } from "~/api/types";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

function taskKey(server: string, taskId: string): string {
  return `${server}\u0000${taskId}`;
}

export function useTaskCompletion() {
  const connections = useWorkspacesStore((state) => state.connections);
  const [busyTaskKey, setBusyTaskKey] = useState<string | null>(null);
  const [error, setError] = useState("");

  async function run(
    server: string,
    task: Task,
    action: (connection: Connection, task: Task) => Promise<void>,
    failure: string,
  ) {
    const connection = connections[server];
    if (connection === undefined) {
      setError("This workspace isn't paired any more.");
      return false;
    }
    const key = taskKey(server, task.id);
    setBusyTaskKey(key);
    setError("");
    try {
      await action(connection, task);
      return true;
    } catch (cause) {
      setError(describeError(cause, failure));
      return false;
    } finally {
      setBusyTaskKey((current) => (current === key ? null : current));
    }
  }

  return {
    markDone: (server: string, task: Task) =>
      run(
        server,
        task,
        (connection, known) => markTaskDone(connection, known),
        "Couldn't mark the task as done.",
      ),
    markNotDone: (server: string, task: Task) =>
      run(
        server,
        task,
        (connection, known) => markTaskNotDone(connection, known),
        "Couldn't mark the task as not done.",
      ),
    isBusy: (server: string, task: Task) => busyTaskKey === taskKey(server, task.id),
    error,
  };
}
