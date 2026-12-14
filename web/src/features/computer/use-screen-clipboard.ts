import type RFB from "@novnc/novnc";
import { type RefObject, useCallback, useEffect, useRef, useState } from "react";

import { isPasteShortcut, pasteKeys } from "~/features/computer/remote-clipboard";

const pasteDelayMs = 150;
const noticeMs = 2_000;

export function useScreenClipboard(
  screenRef: RefObject<RFB | null>,
  containerRef: RefObject<HTMLDivElement | null>,
  control: boolean,
) {
  const [notice, setNotice] = useState<string | null>(null);
  const noticeTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  const showNotice = useCallback((text: string) => {
    clearTimeout(noticeTimer.current);
    setNotice(text);
    noticeTimer.current = setTimeout(() => setNotice(null), noticeMs);
  }, []);

  useEffect(() => () => clearTimeout(noticeTimer.current), []);

  const pasteText = useCallback(
    (text: string) => {
      const screen = screenRef.current;
      if (screen === null || text === "") return;
      screen.clipboardPasteFrom(text);
      setTimeout(() => {
        for (const key of pasteKeys) screenRef.current?.sendKey(key.keysym, key.code, key.down);
      }, pasteDelayMs);
    },
    [screenRef],
  );

  const receiveCopy = useCallback(
    (text: string) => {
      navigator.clipboard.writeText(text).then(
        () => showNotice("Copied from the computer"),
        () => showNotice("Your browser blocked copying to your clipboard"),
      );
    },
    [showNotice],
  );

  useEffect(() => {
    const container = containerRef.current;
    if (!control || container === null) return undefined;
    const keepPasteShortcutLocal = (event: KeyboardEvent) => {
      if (isPasteShortcut(event)) event.stopPropagation();
    };
    const handlePaste = (event: ClipboardEvent) => {
      event.preventDefault();
      pasteText(event.clipboardData?.getData("text/plain") ?? "");
    };
    container.addEventListener("keydown", keepPasteShortcutLocal, true);
    document.addEventListener("paste", handlePaste);
    return () => {
      container.removeEventListener("keydown", keepPasteShortcutLocal, true);
      document.removeEventListener("paste", handlePaste);
    };
  }, [containerRef, control, pasteText]);

  const pasteFromDevice = useCallback(async () => {
    try {
      pasteText(await navigator.clipboard.readText());
    } catch {
      showNotice("Your browser blocked reading your clipboard");
    }
  }, [pasteText, showNotice]);

  return { notice, receiveCopy, pasteFromDevice };
}
