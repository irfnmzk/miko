import type { ComponentProps } from "react";

import { cn } from "~/lib/utils";

export function ComposerContextStrip({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="composer-context-strip"
      className={cn(
        "group/composer-context surface-glass relative flex w-full items-center gap-2 overflow-x-clip px-2 pt-2 text-muted-foreground",
        "gap-1 text-xs font-normal text-foreground/70 dark:text-muted-foreground",
        className,
      )}
      {...props}
    />
  );
}
