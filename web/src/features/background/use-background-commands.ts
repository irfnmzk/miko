import { useState } from "react";

import { describeError, stopBackgroundCommand } from "~/api/client";
import { setSessionError } from "~/state/sessions-store";

export function useBackgroundCommands(sessionId: string) {
  const [open, setOpen] = useState(false);
  const [stopping, setStopping] = useState<ReadonlySet<string>>(() => new Set());

  async function stop(commandId: string) {
    if (stopping.has(commandId)) return;
    setStopping((current) => new Set(current).add(commandId));
    try {
      await stopBackgroundCommand(sessionId, commandId);
    } catch (error) {
      setStopping((current) => withoutId(current, commandId));
      setSessionError(sessionId, describeError(error, "Could not stop the command."));
    }
  }

  return { open, toggle: () => setOpen((current) => !current), stopping, stop };
}

function withoutId(ids: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(ids);
  next.delete(id);
  return next;
}
