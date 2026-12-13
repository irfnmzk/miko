import { ArrowRightIcon } from "lucide-react";

import { buttonVariants } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { cn } from "~/lib/utils";

export function DiffComparisonRefs({ headRef, baseRef }: { headRef: string; baseRef: string }) {
  const comparison = `${headRef} → ${baseRef}`;
  return (
    <div
      className="flex min-w-0 max-w-full items-center gap-2 overflow-hidden text-xs text-muted-foreground"
      aria-label={`Comparing ${headRef} against ${baseRef}`}
    >
      <LabeledTooltipTrigger
        render={
          <span className="flex min-w-[min(3rem,calc(100%-2.75rem))] items-center gap-2 overflow-hidden @max-[20rem]/diff-refs:hidden" />
        }
        label={comparison}
      >
        <span className="min-w-0 max-w-48 truncate">{headRef}</span>
        <ArrowRightIcon className="size-3.5 shrink-0 opacity-70" />
      </LabeledTooltipTrigger>
      <LabeledTooltipTrigger
        render={<span aria-hidden className="hidden @max-[20rem]/diff-refs:inline" />}
        label={comparison}
      >
        vs
      </LabeledTooltipTrigger>
      <span
        className={cn(
          buttonVariants({ variant: "ghost-muted", size: "xs" }),
          "pointer-events-none min-w-9 max-w-48 shrink-0",
        )}
      >
        <span className="min-w-0 truncate">{baseRef}</span>
      </span>
    </div>
  );
}
