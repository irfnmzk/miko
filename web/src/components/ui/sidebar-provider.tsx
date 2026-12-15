import type * as React from "react";

import { SidebarContext } from "~/components/ui/sidebar-context";
import { useSidebarOpenState } from "~/components/ui/use-sidebar-open-state";
import { useSidebarWidth } from "~/components/ui/use-sidebar-width";
import { cn } from "~/lib/utils";

const sidebarWidthIcon = "3rem";

function SidebarProvider({ className, style, children, ...props }: React.ComponentProps<"div">) {
  const sidebarState = useSidebarOpenState();
  const width = useSidebarWidth();

  return (
    <SidebarContext value={{ ...sidebarState, width }}>
      <div
        className={cn("group/sidebar-wrapper flex min-h-svh w-full", className)}
        data-sidebar-state={sidebarState.open && !sidebarState.isMobile ? "expanded" : "collapsed"}
        data-slot="sidebar-wrapper"
        style={{
          "--sidebar-width": `${width.width}px`,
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
