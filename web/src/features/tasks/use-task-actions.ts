import { useState } from "react";

import { describeError, finishTask, reopenTask, stopTask } from "~/api/client";
import type { Task } from "~/api/types";

export function useTaskActions(task: Task) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function run(action: (taskId: string) => Promise<void>, failure: string) {
    setBusy(true);
    setError(null);
    try {
      await action(task.id);
    } catch (cause) {
      setError(describeError(cause, failure));
    } finally {
      setBusy(false);
    }
  }

  return {
    finish: () => run(finishTask, "Could not finish the task."),
    reopen: () => run(reopenTask, "Could not reopen the task."),
    stop: () => run(stopTask, "Could not stop the thread."),
    busy,
    error,
  };
}
