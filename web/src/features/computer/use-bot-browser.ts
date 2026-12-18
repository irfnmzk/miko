import { useCallback, useEffect, useRef, useState } from "react";

import { botBrowserUrl } from "~/api/client";
import type { BrowserInput } from "~/api/types";
import {
  applyBrowserView,
  type BrowserState,
  emptyBrowserState,
  isBrowserShowing,
  parseBrowserView,
} from "~/features/computer/browser-state";
import { nextRetryDelay, type ScreenStatus } from "~/features/computer/screen-status";

const firstRetryDelayMs = 1_000;

export function useBotBrowser(botId: string) {
  const socketRef = useRef<WebSocket | null>(null);
  const reconnectRef = useRef<() => void>(() => undefined);
  const [state, setState] = useState<BrowserState>(emptyBrowserState);
  const [status, setStatus] = useState<ScreenStatus>("connecting");

  useEffect(() => {
    let stopped = false;
    let retryDelay = firstRetryDelayMs;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;

    const connect = () => {
      clearTimeout(retryTimer);
      setStatus("connecting");
      const socket = new WebSocket(botBrowserUrl(botId));
      socket.addEventListener("open", () => setStatus("connected"));
      socket.addEventListener("message", (event: MessageEvent<unknown>) => {
        if (typeof event.data !== "string") return;
        const view = parseBrowserView(event.data);
        if (view === null) return;
        if (isBrowserShowing(view)) retryDelay = firstRetryDelayMs;
        setState((current) => applyBrowserView(current, view));
      });
      socket.addEventListener("close", () => {
        if (socketRef.current === socket) socketRef.current = null;
        if (stopped) return;
        setStatus("disconnected");
        retryTimer = setTimeout(connect, retryDelay);
        retryDelay = nextRetryDelay(retryDelay);
      });
      socketRef.current = socket;
    };

    reconnectRef.current = () => {
      if (stopped || socketRef.current !== null) return;
      retryDelay = firstRetryDelayMs;
      connect();
    };

    connect();
    return () => {
      stopped = true;
      clearTimeout(retryTimer);
      socketRef.current?.close();
      socketRef.current = null;
      setState(emptyBrowserState);
    };
  }, [botId]);

  const send = useCallback((input: BrowserInput) => {
    const socket = socketRef.current;
    if (socket === null || socket.readyState !== WebSocket.OPEN) return;
    socket.send(JSON.stringify(input));
  }, []);

  const reconnectNow = useCallback(() => reconnectRef.current(), []);

  return { state, status, send, reconnectNow };
}
