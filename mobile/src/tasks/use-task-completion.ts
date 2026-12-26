import { useState } from "react";

import { describeError } from "@/api/connection";
import { markTaskDone, markTaskNotDone } from "@/tasks/save-task-completion";
import type { Task } from "~/api/types";
import { useConnection } from "@/workspaces/server-context";

export function useTaskCompletion() {
  const connection = useConnection();
  const [busyTaskId, setBusyTaskId] = useState<string | null>(null);
  const [error, setError] = useState("");

  async function run(task: Task, action: (task: Task) => Promise<void>, failure: string) {
    setBusyTaskId(task.id);
    setError("");
    try {
      await action(task);
      return true;
    } catch (cause) {
      setError(describeError(cause, failure));
      return false;
    } finally {
      setBusyTaskId(null);
    }
  }

  return {
    markDone: (task: Task) =>
      run(task, (known) => markTaskDone(connection, known), "Couldn't mark the task as done."),
    markNotDone: (task: Task) =>
      run(
        task,
        (known) => markTaskNotDone(connection, known),
        "Couldn't mark the task as not done.",
      ),
    busyTaskId,
    error,
  };
}
