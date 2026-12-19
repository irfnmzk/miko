export type ScreenStatus = "connecting" | "connected" | "disconnected" | "unavailable";

const statusLabels: Record<ScreenStatus, string> = {
  connecting: "Starting the bot's screen…",
  connected: "",
  disconnected: "Screen disconnected. Reconnecting…",
  unavailable: "The screen can't load on this device.",
};

export function screenStatusLabel(status: ScreenStatus): string {
  return statusLabels[status];
}

export function nextRetryDelay(previousMs: number): number {
  return Math.min(previousMs * 2, 10_000);
}
