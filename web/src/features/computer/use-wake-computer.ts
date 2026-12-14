import { useState } from "react";

import { describeError, wakeBotComputer } from "~/api/client";

export function useWakeComputer(botId: string) {
  const [requested, setRequested] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function wake() {
    if (requested) return;
    setRequested(true);
    setError(null);
    try {
      await wakeBotComputer(botId);
    } catch (cause) {
      setError(describeError(cause, "Could not wake the computer."));
    } finally {
      setRequested(false);
    }
  }

  return { requested, error, wake };
}
