import type { ComponentProps } from "react";

import { composerOutlineClassName } from "~/features/chat/composer-surface-classes";
import { cn } from "~/lib/utils";

export function ComposerHost({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="composer-host"
      className={cn(
        "relative z-10 w-full rounded-2xl shadow-composer after:z-1 dark:shadow-none",
        composerOutlineClassName,
        className,
      )}
      {...props}
    />
  );
}
