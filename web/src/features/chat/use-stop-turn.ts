import { useState } from "react";

import { cancelTurn, describeError } from "~/api/client";
import { setSessionError } from "~/state/sessions-store";

export function useStopTurn(sessionId: string, running: boolean) {
  const [stopping, setStopping] = useState(false);
  if (stopping && !running) setStopping(false);

  async function stop() {
    if (stopping) return;
    setStopping(true);
    try {
      await cancelTurn(sessionId);
    } catch (error) {
      setStopping(false);
      setSessionError(sessionId, describeError(error, "Could not stop the turn."));
    }
  }

  return { stopping, stop };
}
