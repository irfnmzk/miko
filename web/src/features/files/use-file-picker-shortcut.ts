import { useEffect } from "react";

import { isModShortcut, platformIsMac } from "~/lib/mod-shortcut";
import { toggleFilePicker } from "~/state/file-picker-store";

export function useFilePickerShortcut() {
  useEffect(() => {
    const mac = platformIsMac(navigator.platform);
    const handleKeyDown = (event: KeyboardEvent) => {
      if (!isModShortcut(event, "p", mac)) return;
      event.preventDefault();
      toggleFilePicker();
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, []);
}
