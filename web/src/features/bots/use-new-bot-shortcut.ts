import { useEffect } from "react";

import { isModShortcut, platformIsMac } from "~/lib/mod-shortcut";
import { openCreateBotDialog } from "~/state/bot-dialogs-store";

export function useNewBotShortcut() {
  useEffect(() => {
    const mac = platformIsMac(navigator.platform);
    function handleKeyDown(event: KeyboardEvent) {
      if (event.defaultPrevented || !isModShortcut(event, "n", mac)) return;
      event.preventDefault();
      openCreateBotDialog();
    }
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, []);
}
