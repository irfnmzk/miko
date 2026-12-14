import type * as React from "react";

import { SidebarContext } from "~/components/ui/sidebar-context";
import { useSidebarOpenState } from "~/components/ui/use-sidebar-open-state";
import { cn } from "~/lib/utils";

const sidebarWidth = "16rem";
const sidebarWidthIcon = "3rem";

function SidebarProvider({ className, style, children, ...props }: React.ComponentProps<"div">) {
  const sidebarState = useSidebarOpenState();

  return (
    <SidebarContext value={sidebarState}>
      <div
        className={cn("group/sidebar-wrapper flex min-h-svh w-full", className)}
        data-sidebar-state={sidebarState.open && !sidebarState.isMobile ? "expanded" : "collapsed"}
        data-slot="sidebar-wrapper"
        style={{
          "--sidebar-width": sidebarWidth,
          "--sidebar-width-icon": sidebarWidthIcon,
          "--workspace-titlebar-content-left":
            "calc(var(--workspace-controls-left) + var(--workspace-titlebar-control-size) + var(--workspace-titlebar-control-gap))",
          ...style,
        }}
        {...props}
      >
        {children}
      </div>
    </SidebarContext>
  );
}

export { SidebarProvider };
