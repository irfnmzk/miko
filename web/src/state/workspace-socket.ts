import { isEvent } from "~/api/guards";
import type { Event } from "~/api/types";
import { applyEvent } from "~/state/apply-event";

const initialRetryDelayMs = 500;
const maximumRetryDelayMs = 10_000;

interface SocketOptions {
  onOpen: () => void;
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

export function connectWorkspaceSocket({ onOpen }: SocketOptions): () => void {
  let socket: WebSocket | null = null;
  let retryDelayMs = initialRetryDelayMs;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let stopped = false;

  function scheduleReconnect() {
    if (stopped) return;
    retryTimer = setTimeout(open, retryDelayMs);
    retryDelayMs = Math.min(retryDelayMs * 2, maximumRetryDelayMs);
  }

  function open() {
    socket = new WebSocket(socketUrl());
    socket.addEventListener("open", () => {
      retryDelayMs = initialRetryDelayMs;
      sendPresence(socket);
      onOpen();
    });
    socket.addEventListener("message", handleMessage);
    socket.addEventListener("close", scheduleReconnect);
  }

  function reportVisibility() {
    sendPresence(socket);
  }

  open();
  document.addEventListener("visibilitychange", reportVisibility);

  return () => {
    stopped = true;
    document.removeEventListener("visibilitychange", reportVisibility);
    clearTimeout(retryTimer);
    socket?.close();
  };
}
