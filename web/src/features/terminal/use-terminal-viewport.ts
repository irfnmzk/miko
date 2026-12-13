import { useEffect, useLayoutEffect, useRef } from "react";

import {
  startTerminalSession,
  type TerminalSessionController,
} from "~/features/terminal/terminal-session";
import { clearTerminalFocusRequest, useTerminalStore } from "~/state/terminal-store";

export function useTerminalViewport({
  sessionId,
  terminalId,
  visible,
}: {
  sessionId: string;
  terminalId: string;
  visible: boolean;
}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const controllerRef = useRef<TerminalSessionController | null>(null);
  const visibleRef = useRef(visible);
  const focusRequested = useTerminalStore(
    (state) => state.pendingFocusBySession[sessionId] === terminalId,
  );

  useEffect(() => {
    const mount = containerRef.current;
    if (!mount) return undefined;
    const controller = startTerminalSession(mount, terminalId, visibleRef.current);
    controllerRef.current = controller;
    return () => {
      controller.dispose();
      controllerRef.current = null;
    };
  }, [terminalId]);

  useLayoutEffect(() => {
    visibleRef.current = visible;
    controllerRef.current?.setVisible(visible);
  }, [visible]);

  useEffect(() => {
    if (!focusRequested || !visible) return;
    controllerRef.current?.focus();
    clearTerminalFocusRequest(sessionId);
  }, [focusRequested, visible, sessionId]);

  return containerRef;
}
