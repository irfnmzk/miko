import { slimeFrames } from "~/features/bots/slime-outline";
import { StatusBadge } from "~/features/tasks/status-badge";
import { StatusFace } from "~/features/tasks/status-face";
import { type StatusLook, statusColor } from "~/features/tasks/status-look";
import { cn } from "~/lib/utils";

function SlimeShape({ look }: { look: StatusLook }) {
  const outline = slimeFrames("mochi")[0] ?? "";
  const color = statusColor(look.tone);
  if (look.tone === "todo") {
    return <path d={outline} fill="none" stroke={color} strokeWidth="7" strokeDasharray="11 9" />;
  }
  return <path d={outline} fill={color} />;
}

export function StatusSlime({ look, className }: { look: StatusLook; className?: string }) {
  return (
    <svg
      viewBox="0 8 128 96"
      className={cn("h-[1.125rem] w-6 shrink-0 overflow-visible", className)}
      aria-hidden
    >
      <g className="status-slime" data-tone={look.tone}>
        <SlimeShape look={look} />
        <StatusFace face={look.face} color={statusColor(look.tone)} />
      </g>
      {look.badge === null ? null : (
        <g transform="translate(70 52) scale(0.52)">
          <StatusBadge badge={look.badge} tone={look.tone} />
        </g>
      )}
    </svg>
  );
}
