import type RFB from "@novnc/novnc";
import { useCallback, useEffect, useRef, useState } from "react";

import { botScreenUrl } from "~/api/client";
import { loadScreenViewer, type ScreenViewer } from "~/features/computer/load-screen-viewer";
import { copiedText } from "~/features/computer/remote-clipboard";
import { nextRetryDelay, type ScreenStatus } from "~/features/computer/screen-status";
import { useScreenClipboard } from "~/features/computer/use-screen-clipboard";

const firstRetryDelayMs = 1_000;

function applyZoom(screen: RFB, zoomed: boolean) {
  screen.scaleViewport = !zoomed;
  screen.clipViewport = zoomed;
  screen.dragViewport = zoomed;
}

export function useBotScreen(botId: string, control: boolean, zoomed = false) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const screenRef = useRef<RFB | null>(null);
  const controlRef = useRef(control);
  const zoomedRef = useRef(zoomed);
  const [status, setStatus] = useState<ScreenStatus>("connecting");
  const clipboard = useScreenClipboard(screenRef, containerRef, control);
  const { receiveCopy } = clipboard;

  useEffect(() => {
    const container = containerRef.current;
    if (container === null) return undefined;
    let stopped = false;
    let retryDelay = firstRetryDelayMs;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;

    let viewer: ScreenViewer | null = null;

    const connect = () => {
      if (viewer === null) return;
      setStatus("connecting");
      const screen = new viewer(container, botScreenUrl(botId), { wsProtocols: ["binary"] });
      applyZoom(screen, zoomedRef.current);
      screen.resizeSession = false;
      screen.background = "transparent";
      screen.viewOnly = !controlRef.current;
      screen.addEventListener("clipboard", (event) => {
        const text = copiedText(event);
        if (text !== null) receiveCopy(text);
      });
      screen.addEventListener("connect", () => {
        retryDelay = firstRetryDelayMs;
        setStatus("connected");
      });
      screen.addEventListener("disconnect", () => {
        if (screenRef.current === screen) screenRef.current = null;
        if (stopped) return;
        setStatus("disconnected");
        retryTimer = setTimeout(connect, retryDelay);
        retryDelay = nextRetryDelay(retryDelay);
      });
      screenRef.current = screen;
    };

    loadScreenViewer().then(
      (loaded) => {
        viewer = loaded;
        if (!stopped) connect();
      },
      () => {
        if (!stopped) setStatus("unavailable");
      },
    );
    return () => {
      stopped = true;
      clearTimeout(retryTimer);
      screenRef.current?.disconnect();
      screenRef.current = null;
    };
  }, [botId, receiveCopy]);

  useEffect(() => {
    controlRef.current = control;
    const screen = screenRef.current;
    if (screen === null) return;
    screen.viewOnly = !control;
    if (control) screen.focus();
  }, [control]);

  useEffect(() => {
    zoomedRef.current = zoomed;
    if (screenRef.current !== null) applyZoom(screenRef.current, zoomed);
  }, [zoomed]);

  const sendKeysym = useCallback((keysym: number) => {
    screenRef.current?.sendKey(keysym, null);
  }, []);

  return {
    containerRef,
    status,
    sendKeysym,
    clipboardNotice: clipboard.notice,
    pasteFromDevice: clipboard.pasteFromDevice,
  };
}
