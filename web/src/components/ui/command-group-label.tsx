import type * as React from "react";

import { cn } from "~/lib/utils";

function CommandGroupLabel({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      className={cn("px-2 py-1.5 font-medium text-muted-foreground text-xs", className)}
      data-slot="command-group-label"
      role="presentation"
      {...props}
    />
  );
}

export { CommandGroupLabel };
