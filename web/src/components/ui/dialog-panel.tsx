import type * as React from "react";

import { cn } from "~/lib/utils";

function DialogPanel({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      className={cn("min-h-0 space-y-4 overflow-y-auto px-6 pt-1 pb-6", className)}
      data-slot="dialog-panel"
      {...props}
    />
  );
}

export { DialogPanel };
