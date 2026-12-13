import { ChevronDownIcon, ChevronRightIcon } from "lucide-react";

import { formatDuration } from "~/lib/durations";

export function TurnFoldRow({
  durationMs,
  expanded,
  onToggle,
}: {
  durationMs: number;
  expanded: boolean;
  onToggle: () => void;
}) {
  const Chevron = expanded ? ChevronDownIcon : ChevronRightIcon;
  return (
    <div className="group/timeline-row border-b border-border/60 pb-2 pe-0.5 pt-1">
      <div className="relative flex items-center gap-1">
        <button
          type="button"
          aria-expanded={expanded}
          onClick={onToggle}
          className="flex min-w-0 cursor-pointer select-none items-center gap-1 rounded-md px-1 text-sm leading-relaxed text-muted-foreground tabular-nums transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/70"
        >
          <span>Worked for {formatDuration(durationMs)}</span>
          <Chevron className="size-3.5 shrink-0" />
        </button>
      </div>
    </div>
  );
}
