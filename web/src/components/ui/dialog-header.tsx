import type * as React from "react";

import { cn } from "~/lib/utils";

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      className={cn("flex flex-col gap-2 p-6 pb-3 max-sm:pb-4", className)}
      data-slot="dialog-header"
      {...props}
    />
  );
}

export { DialogHeader };
