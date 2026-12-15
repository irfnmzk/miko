import type { Connection } from "~/api/types";
import { ConnectionConnected, ConnectionNeedsSignIn } from "~/api/types";

export type StatusTone = "good" | "warning" | "bad";

export interface ConnectionStatusView {
  tone: StatusTone;
  text: string;
}

export function connectionStatusView(connection: Connection): ConnectionStatusView {
  if (connection.status === ConnectionNeedsSignIn)
    return { tone: "warning", text: "Sign in again" };
  if (connection.status !== ConnectionConnected) return { tone: "bad", text: "Error" };
  if (connection.changedTools > 0) return { tone: "warning", text: "Tools changed" };
  return { tone: "good", text: "Connected" };
}

export function botNames(connection: Connection, names: Map<string, string>): string {
  return connection.botIds
    .map((botId) => names.get(botId))
    .filter((name) => name !== undefined)
    .join(", ");
}
