import type * as React from "react";

import { cn } from "~/lib/utils";

function EmptyTitle({ className, ...props }: React.ComponentProps<"div">) {
  return <div className={cn("text-title", className)} data-slot="empty-title" {...props} />;
}

export { EmptyTitle };
