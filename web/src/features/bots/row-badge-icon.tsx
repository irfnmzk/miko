import type { RowBadge } from "~/features/bots/row-badge";
import { StatusBadge } from "~/features/tasks/status-badge";
import { cn } from "~/lib/utils";

export function RowBadgeIcon({ badge, className }: { badge: RowBadge; className?: string }) {
  return (
    <svg
      role="img"
      aria-label={badge.label}
      viewBox="-6 -6 112 112"
      className={cn("size-3.5 shrink-0 overflow-visible", className)}
    >
      <title>{badge.label}</title>
      <StatusBadge badge={badge.badge} tone={badge.tone} />
    </svg>
  );
}
