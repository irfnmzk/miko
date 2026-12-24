import { useState } from "react";

import type { BackgroundCommand } from "~/api/types";

import { describeError } from "@/api/connection";
import { stopBackgroundCommand } from "@/api/endpoints";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

const noCommands: BackgroundCommand[] = [];

function withoutId(ids: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(ids);
  next.delete(id);
  return next;
}

export function useBackgroundCommands(sessionId: string) {
  const connection = useConnection();
  const commands = useLive((live) => live.sessions[sessionId]?.background ?? noCommands);
  const [open, setOpen] = useState(false);
  const [stopping, setStopping] = useState<ReadonlySet<string>>(() => new Set());
  const [error, setError] = useState("");

  async function stop(commandId: string) {
    if (stopping.has(commandId)) return;
    setError("");
    setStopping((current) => new Set(current).add(commandId));
    try {
      await stopBackgroundCommand(connection, sessionId, commandId);
    } catch (failure) {
      setStopping((current) => withoutId(current, commandId));
      setError(describeError(failure, "Couldn't stop the command."));
    }
  }

  return {
    commands,
    open,
    toggle: () => setOpen((current) => !current),
    stopping,
    error,
    stop: (commandId: string) => void stop(commandId),
  };
}
