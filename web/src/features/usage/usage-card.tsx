import type { Usage } from "~/api/types";
import { cn } from "~/lib/utils";
import {
  checkedLine,
  filledWidth,
  formatCredits,
  isRunningLow,
  leftLine,
} from "~/features/usage/usage-text";

export function UsageCard({ usage }: { usage: Usage }) {
  return (
    <div className="flex flex-col gap-3 rounded-xl border border-border/60 bg-card/40 p-4 shadow-xs/5">
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm text-muted-foreground">{usage.agent} credits</span>
        {usage.plan ? (
          <span className="rounded-md bg-muted px-2 py-0.5 text-xs font-medium text-foreground">
            {usage.plan}
          </span>
        ) : null}
      </div>
      <p className="text-2xl font-semibold tabular-nums">
        {formatCredits(usage.used)}
        <span className="text-base font-normal text-muted-foreground">
          {" "}
          of {formatCredits(usage.included)} used
        </span>
      </p>
      <div
        role="meter"
        aria-label="Credits used"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={usage.percent}
        className="h-2 overflow-hidden rounded-full bg-muted"
      >
        <div
          className={cn("h-full rounded-full", isRunningLow(usage) ? "bg-warning" : "bg-primary")}
          style={{ width: filledWidth(usage) }}
        />
      </div>
      <p className="text-sm text-muted-foreground tabular-nums">{leftLine(usage)}</p>
      {usage.details.length > 0 ? (
        <ul className="flex flex-col gap-1 text-xs text-muted-foreground">
          {usage.details.map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
      ) : null}
      <p className="text-xs text-muted-foreground/80">{checkedLine(usage.checkedAt)}</p>
    </div>
  );
}
