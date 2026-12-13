import { useState } from "react";
import { useShallow } from "zustand/react/shallow";

import {
  reconcileMountedTerminalSessions,
  sameSessionIds,
} from "~/features/terminal/mounted-terminal-sessions";
import { useTerminalStore } from "~/state/terminal-store";

export function useMountedTerminalSessions(activeSessionId: string): string[] {
  const knownSessionIds = useTerminalStore(useShallow((state) => Object.keys(state.openBySession)));
  const activeOpen = useTerminalStore((state) => state.openBySession[activeSessionId] === true);
  const [mounted, setMounted] = useState<string[]>([]);
  const next = reconcileMountedTerminalSessions({
    current: mounted,
    knownSessionIds,
    activeSessionId,
    activeOpen,
  });
  if (!sameSessionIds(next, mounted)) setMounted(next);
  return next;
}
