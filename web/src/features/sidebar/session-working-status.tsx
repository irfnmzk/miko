import { CircleDashedIcon } from "lucide-react";

import { elapsedMs, formatWorkingDurationLabel } from "~/lib/durations";
import { useNow } from "~/lib/use-now";

export function SessionWorkingStatus({ startedAt }: { startedAt: string }) {
  const nowMs = useNow(1_000);
  return (
    <span className="inline-flex items-center gap-1 font-medium text-info-foreground">
      <CircleDashedIcon aria-hidden className="size-4 shrink-0" />
      Working
      <span aria-hidden>
        <span className="tabular-nums">
          {formatWorkingDurationLabel(elapsedMs(startedAt, nowMs))}
        </span>
      </span>
    </span>
  );
}
