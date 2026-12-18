import type { StatusBadge, StatusTone } from "~/features/tasks/status-look";

export interface RowBadge {
  badge: StatusBadge;
  tone: StatusTone;
  label: string;
}

export function rowBadgeOf({
  running,
  unread,
  needsYou,
}: {
  running: boolean;
  unread: boolean;
  needsYou: boolean;
}): RowBadge | null {
  if (needsYou) return { badge: "alert", tone: "needs", label: "Needs you" };
  if (running) return { badge: "arc", tone: "working", label: "Working" };
  if (unread) return { badge: "dots", tone: "working", label: "New reply" };
  return null;
}
