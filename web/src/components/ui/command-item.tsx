import type * as React from "react";

import { cn } from "~/lib/utils";

function CommandItem({
  className,
  highlighted,
  ...props
}: React.ComponentProps<"div"> & { highlighted: boolean }) {
  return (
    <div
      role="option"
      aria-selected={highlighted}
      data-highlighted={highlighted ? "" : undefined}
      className={cn(
        "flex min-h-8 cursor-default select-none items-center gap-2 rounded-sm px-2 py-1 text-base outline-none hover:bg-accent sm:min-h-7 sm:text-sm [&_svg:not([class*='text-'])]:text-muted-foreground",
        "rounded-lg py-1.5 data-highlighted:bg-(--contrast-command-highlight) data-highlighted:text-foreground",
        className,
      )}
      data-slot="command-item"
      {...props}
    />
  );
}

export { CommandItem };
