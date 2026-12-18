import type { Task } from "~/api/types";
import {
  TaskBlocked,
  TaskDone,
  TaskDropped,
  TaskNeedsYou,
  TaskReview,
  TaskWorking,
} from "~/api/types";

export type StatusTone = "needs" | "ready" | "working" | "blocked" | "done" | "todo";
export type StatusFace = "busy" | "surprised" | "happy" | "flat" | "content" | "waiting";
export type StatusBadge = "arc" | "alert" | "sparkle" | "pause" | "check" | "minus" | "dots";

export interface StatusLook {
  tone: StatusTone;
  face: StatusFace;
  badge: StatusBadge | null;
}

const looks: Readonly<Record<string, StatusLook>> = {
  [TaskNeedsYou]: { tone: "needs", face: "surprised", badge: "alert" },
  [TaskReview]: { tone: "ready", face: "happy", badge: "sparkle" },
  [TaskWorking]: { tone: "working", face: "busy", badge: "arc" },
  [TaskBlocked]: { tone: "blocked", face: "flat", badge: "pause" },
  [TaskDone]: { tone: "done", face: "content", badge: "check" },
  [TaskDropped]: { tone: "done", face: "flat", badge: "minus" },
};

const todoLook: StatusLook = { tone: "todo", face: "waiting", badge: null };

export function statusLookOf(task: Task): StatusLook {
  return looks[task.state] ?? todoLook;
}

export function statusColor(tone: StatusTone): string {
  return tone === "todo" ? "var(--status-done)" : `var(--status-${tone})`;
}
