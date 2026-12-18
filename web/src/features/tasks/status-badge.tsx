import { StatusBadgeGlyph } from "~/features/tasks/status-badge-glyph";
import {
  type StatusBadge as Badge,
  type StatusTone,
  statusColor,
} from "~/features/tasks/status-look";

export function StatusBadge({ badge, tone }: { badge: Badge; tone: StatusTone }) {
  return (
    <>
      <circle
        cx="50"
        cy="50"
        r="46"
        fill={statusColor(tone)}
        stroke="var(--status-cutout, var(--background))"
        strokeWidth="12"
      />
      <StatusBadgeGlyph badge={badge} />
    </>
  );
}
