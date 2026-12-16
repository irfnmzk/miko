import type { ReactNode } from "react";

import { cn } from "~/lib/utils";

export function CardActions({
  children,
  stacked = false,
}: {
  children: ReactNode;
  stacked?: boolean;
}) {
  return (
    <div
      className={cn(
        "flex flex-wrap items-center gap-1.5",
        stacked && "max-sm:w-full max-sm:flex-col-reverse max-sm:items-stretch",
      )}
    >
      {children}
    </div>
  );
}
