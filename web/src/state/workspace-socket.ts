import { isEvent } from "~/api/guards";
import type { Event } from "~/api/types";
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

function sendPresence(socket: WebSocket | null) {
  if (socket?.readyState !== WebSocket.OPEN) return;
  const visible = document.visibilityState === "visible";
  socket.send(JSON.stringify({ type: "presence", visible }));
}

function handleMessage(message: MessageEvent) {
  const event = parseEvent(message.data);
  if (event) applyEvent(event);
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

  open();
  document.addEventListener("visibilitychange", handleVisibility);
  window.addEventListener("online", reconnectNow);

  return () => {
    stopped = true;
    document.removeEventListener("visibilitychange", handleVisibility);
    window.removeEventListener("online", reconnectNow);
    clearTimeout(retryTimer);
    socket?.close();
  };
}
