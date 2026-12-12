import type * as React from "react";

import { cn } from "~/lib/utils";

function SidebarInset({ className, ...props }: React.ComponentProps<"main">) {
  return (
    <main
      className={cn(
        "relative flex min-w-0 w-full flex-1 flex-col bg-background surface-grain",
        className,
      )}
      data-slot="sidebar-inset"
      {...props}
    />
  );
}

export { SidebarInset };
