import { isEvent } from "~/api/guards";
import { EventNotice, type Event } from "~/api/types";
import { showDesktopNotice } from "~/features/notifications/desktop-notice";
import { applyEvent } from "~/state/apply-event";

const initialRetryDelayMs = 500;
const maximumRetryDelayMs = 10_000;
const reconnectAfterHiddenMs = 20_000;

interface SocketOptions {
  onOpen: () => void;
}

interface ReturnState {
  hiddenForMs: number | null;
  open: boolean;
}

export function shouldReconnectOnReturn({ hiddenForMs, open }: ReturnState): boolean {
  if (!open) return true;
  return hiddenForMs !== null && hiddenForMs > reconnectAfterHiddenMs;
}

function socketUrl(): string {
  const protocol = location.protocol === "https:" ? "wss" : "ws";
  return `${protocol}://${location.host}/ws`;
}

function parseEvent(data: unknown): Event | null {
  if (typeof data !== "string") return null;
  try {
    const parsed: unknown = JSON.parse(data);
    return isEvent(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

function isFocused(): boolean {
  return document.visibilityState === "visible" && document.hasFocus();
}

function sendPresence(socket: WebSocket | null) {
  if (socket?.readyState !== WebSocket.OPEN) return;
  socket.send(JSON.stringify({ type: "presence", focused: isFocused() }));
}

function handleMessage(message: MessageEvent) {
  const event = parseEvent(message.data);
  if (event === null) return;
  if (event.type === EventNotice && event.notice) {
    showDesktopNotice(event.notice);
    return;
  }
  applyEvent(event);
}

function isOpenOrOpening(socket: WebSocket | null): boolean {
  return socket?.readyState === WebSocket.OPEN || socket?.readyState === WebSocket.CONNECTING;
}

export function connectWorkspaceSocket({ onOpen }: SocketOptions): () => void {
  let socket: WebSocket | null = null;
  let retryDelayMs = initialRetryDelayMs;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let hiddenAt: number | null = null;
  let stopped = false;

  function scheduleReconnect() {
    if (stopped) return;
    retryTimer = setTimeout(open, retryDelayMs);
    retryDelayMs = Math.min(retryDelayMs * 2, maximumRetryDelayMs);
  }

  function open() {
    const current = new WebSocket(socketUrl());
    socket = current;
    current.addEventListener("open", () => {
      retryDelayMs = initialRetryDelayMs;
      sendPresence(current);
      onOpen();
    });
    current.addEventListener("message", handleMessage);
    current.addEventListener("close", () => {
      if (socket === current) scheduleReconnect();
    });
  }

  function reconnectNow() {
    if (stopped) return;
    clearTimeout(retryTimer);
    retryDelayMs = initialRetryDelayMs;
    const previous = socket;
    socket = null;
    previous?.close();
    open();
  }

  function handleVisibility() {
    if (document.visibilityState === "hidden") {
      hiddenAt = Date.now();
      sendPresence(socket);
      return;
    }
    const hiddenForMs = hiddenAt === null ? null : Date.now() - hiddenAt;
    hiddenAt = null;
    if (shouldReconnectOnReturn({ hiddenForMs, open: isOpenOrOpening(socket) })) {
      reconnectNow();
      return;
    }
    sendPresence(socket);
  }

  function handleFocusChange() {
    setTimeout(() => sendPresence(socket), 0);
  }

  open();
  document.addEventListener("visibilitychange", handleVisibility);
  window.addEventListener("focus", handleFocusChange);
  window.addEventListener("blur", handleFocusChange);
  window.addEventListener("online", reconnectNow);

  return () => {
    stopped = true;
    document.removeEventListener("visibilitychange", handleVisibility);
    window.removeEventListener("focus", handleFocusChange);
    window.removeEventListener("blur", handleFocusChange);
    window.removeEventListener("online", reconnectNow);
    clearTimeout(retryTimer);
    socket?.close();
  };
}
