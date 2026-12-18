import { useState } from "react";

import { describeError, startBotBrowser } from "~/api/client";

export function useStartBrowser(botId: string, onStarted: () => void) {
  const [starting, setStarting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function start() {
    if (starting) return;
    setStarting(true);
    setError(null);
    try {
      await startBotBrowser(botId);
      onStarted();
    } catch (cause) {
      setError(describeError(cause, "Could not open the browser."));
    } finally {
      setStarting(false);
    }
  }

  return { starting, error, start };
}
