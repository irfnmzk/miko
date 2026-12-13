import { useEffect } from "react";

import { isDiffToggleShortcut } from "~/features/diff/diff-toggle-shortcut";
import { platformIsMac } from "~/lib/mod-shortcut";
import { toggleRightPanelTab } from "~/state/right-panel-store";

export function useDiffToggleShortcut(sessionId: string) {
  useEffect(() => {
    const mac = platformIsMac(navigator.platform);
    const handleKeyDown = (event: KeyboardEvent) => {
      if (!isDiffToggleShortcut(event, mac)) return;
      event.preventDefault();
      toggleRightPanelTab(sessionId, "diff");
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [sessionId]);
}
