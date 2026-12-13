import type { Terminal } from "~/api/types";
import {
  activateTerminal,
  closeTerminalTab,
  launchTerminal,
  reportTerminalFailure,
} from "~/features/terminal/terminal-actions";
import { activeTerminalId, sessionTerminals, useTerminalStore } from "~/state/terminal-store";

function close(terminal: Terminal) {
  reportTerminalFailure(closeTerminalTab(terminal));
}

export function useTerminalDrawer(sessionId: string) {
  const terminals = useTerminalStore((state) => sessionTerminals(state, sessionId));
  const activeId = useTerminalStore((state) => activeTerminalId(state, sessionId));
  return {
    terminals,
    activeId,
    newTerminal: () => reportTerminalFailure(launchTerminal(sessionId)),
    select: (terminal: Terminal) => activateTerminal(sessionId, terminal.id),
    close,
    closeActive: () => {
      const active = terminals.find((terminal) => terminal.id === activeId);
      if (active) close(active);
    },
  };
}
