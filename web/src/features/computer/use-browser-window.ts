import { useState } from "react";

import { describeError, setBotBrowserWindow } from "~/api/client";

export function useBrowserWindow(botId: string, visible: boolean) {
  const [switching, setSwitching] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function toggle() {
    if (switching) return;
    setSwitching(true);
    setError(null);
    try {
      await setBotBrowserWindow(botId, !visible);
    } catch (cause) {
      setError(describeError(cause, "Could not switch the browser window."));
    } finally {
      setSwitching(false);
    }
  }

  return { switching, error, toggle };
}
