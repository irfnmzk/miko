import { ChevronRightIcon } from "lucide-react";

import { formatDuration } from "~/lib/durations";

export function TurnFoldRow({ durationMs }: { durationMs: number }) {
  return (
    <div className="group/timeline-row border-b border-border/60 pb-2 pe-0.5 pt-1">
      <div className="relative flex items-center gap-1">
        <div className="flex min-w-0 select-none items-center gap-1 rounded-md px-1 text-sm leading-relaxed text-muted-foreground tabular-nums">
          <span>Worked for {formatDuration(durationMs)}</span>
          <ChevronRightIcon aria-hidden className="size-3.5 shrink-0" />
        </div>
      </div>
    </div>
  );
}
