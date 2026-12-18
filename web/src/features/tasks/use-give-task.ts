import { useState } from "react";

import { describeError, giveTask } from "~/api/client";
import type { Task } from "~/api/types";

export function useGiveTask(task: Task) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function give(botId: string) {
    setBusy(true);
    setError(null);
    try {
      await giveTask(task.id, botId);
    } catch (cause) {
      setError(describeError(cause, "Could not give the task."));
    } finally {
      setBusy(false);
    }
  }

  return { give, busy, error };
}
