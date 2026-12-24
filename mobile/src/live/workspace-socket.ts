import { AppState, type AppStateStatus } from "react-native";

import { isEvent } from "~/api/guards";
import type { Event } from "~/api/types";

import type { Connection } from "@/api/connection";
import { applyEvent } from "@/live/apply-event";
import { openHeaderSocket } from "@/live/header-socket";
import { setConnected } from "@/live/live-store";

const initialRetryDelayMs = 500;
const maximumRetryDelayMs = 10_000;

export function socketUrl(server: string): string {
  return `${server.replace(/^http/, "ws")}/ws`;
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

export function nextRetryDelay(current: number): number {
  return Math.min(current * 2, maximumRetryDelayMs);
}

interface SocketOptions {
  onOpen: () => void;
  onEvent: (event: Event) => void;
}

export function connectWorkspace(connection: Connection, options: SocketOptions): () => void {
  let socket: WebSocket | null = null;
  let stopped = false;
  let retryDelay = initialRetryDelayMs;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;

  function sendPresence(): void {
    if (socket?.readyState !== WebSocket.OPEN) return;
    const focused = AppState.currentState === "active";
    socket.send(JSON.stringify({ type: "presence", focused }));
  }

  function open(): void {
    const headers = { Authorization: `Bearer ${connection.token}` };
    const current = openHeaderSocket(socketUrl(connection.server), headers);
    socket = current;
    current.addEventListener("open", () => {
      retryDelay = initialRetryDelayMs;
      setConnected(connection.server, true);
      sendPresence();
      options.onOpen();
    });
    current.addEventListener("message", (message) => {
      const event = parseEvent(message.data);
      if (event !== null) options.onEvent(event);
    });
    current.addEventListener("close", () => {
      setConnected(connection.server, false);
      if (stopped || socket !== current) return;
      retryTimer = setTimeout(open, retryDelay);
      retryDelay = nextRetryDelay(retryDelay);
    });
  }

  function reconnectNow(): void {
    clearTimeout(retryTimer);
    retryDelay = initialRetryDelayMs;
    const previous = socket;
    socket = null;
    previous?.close();
    open();
  }

  function handleAppState(state: AppStateStatus): void {
    if (state === "active" && socket?.readyState !== WebSocket.OPEN) {
      reconnectNow();
      return;
    }
    sendPresence();
  }

  open();
  const subscription = AppState.addEventListener("change", handleAppState);
  return () => {
    stopped = true;
    subscription.remove();
    clearTimeout(retryTimer);
    socket?.close();
  };
}

export function startLive(
  connection: Connection,
  onOpen: () => void,
  onEvent: (event: Event) => void,
): () => void {
  return connectWorkspace(connection, {
    onOpen,
    onEvent: (event) => {
      applyEvent(connection.server, event);
      onEvent(event);
    },
  });
}
