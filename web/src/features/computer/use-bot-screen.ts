import RFB from "@novnc/novnc";
import { useCallback, useEffect, useRef, useState } from "react";

import { botScreenUrl } from "~/api/client";
import { nextRetryDelay, type ScreenStatus } from "~/features/computer/screen-status";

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

  useEffect(() => {
    const container = containerRef.current;
    if (container === null) return undefined;
    let stopped = false;
    let retryDelay = firstRetryDelayMs;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;

    const connect = () => {
      setStatus("connecting");
      const screen = new RFB(container, botScreenUrl(botId), { wsProtocols: ["binary"] });
      applyZoom(screen, zoomedRef.current);
      screen.resizeSession = false;
      screen.background = "transparent";
      screen.viewOnly = !controlRef.current;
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

    connect();
    return () => {
      stopped = true;
      clearTimeout(retryTimer);
      screenRef.current?.disconnect();
      screenRef.current = null;
    };
  }, [botId]);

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

  return { containerRef, status, sendKeysym };
}
