import { useEffect } from "react";

import { reportTerminalFailure, toggleTerminalDrawer } from "~/features/terminal/terminal-actions";
import { isTerminalToggleShortcut } from "~/features/terminal/terminal-shortcuts";
import { platformIsMac } from "~/lib/mod-shortcut";

export function useTerminalToggleShortcut(sessionId: string) {
  useEffect(() => {
    const mac = platformIsMac(navigator.platform);
    const handleKeyDown = (event: KeyboardEvent) => {
      if (!isTerminalToggleShortcut(event, mac)) return;
      event.preventDefault();
      reportTerminalFailure(toggleTerminalDrawer(sessionId));
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [sessionId]);
}
