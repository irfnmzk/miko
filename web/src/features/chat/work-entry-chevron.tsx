import { ChevronRightIcon } from "lucide-react";

import { cn } from "~/lib/utils";

export function WorkEntryChevron({
  expanded,
  wrapLabel,
}: {
  expanded: boolean;
  wrapLabel: boolean;
}) {
  return (
    <span
      className={cn(
        "flex size-4 shrink-0 items-center justify-center",
        wrapLabel && "mt-1",
        !expanded &&
          "opacity-0 transition-opacity group-hover/timeline-row:opacity-100 group-focus-within/timeline-row:opacity-100 pointer-coarse:opacity-100",
      )}
      aria-hidden
    >
      <ChevronRightIcon
        className={cn(
          "size-3 shrink-0 text-icon-muted opacity-70 transition-transform duration-200",
          expanded && "rotate-90",
        )}
      />
    </span>
  );
}
