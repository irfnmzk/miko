import { useEffect } from "react";

import { isDiffToggleShortcut, platformIsMac } from "~/features/diff/diff-toggle-shortcut";
import { toggleDiffPanel } from "~/state/diff-panel-store";

export function useDiffToggleShortcut(sessionId: string) {
  useEffect(() => {
    const mac = platformIsMac(navigator.platform);
    const handleKeyDown = (event: KeyboardEvent) => {
      if (!isDiffToggleShortcut(event, mac)) return;
      event.preventDefault();
      toggleDiffPanel(sessionId);
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [sessionId]);
}
