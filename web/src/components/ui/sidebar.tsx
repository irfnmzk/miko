import type * as React from "react";

import { ResizeHandle } from "~/components/ui/resize-handle";
import { useSidebar } from "~/components/ui/sidebar-context";
import { SidebarSheet } from "~/components/ui/sidebar-sheet";
import { cn } from "~/lib/utils";

function Sidebar({ className, children, ...props }: React.ComponentProps<"div">) {
  const { open, isMobile, openMobile, setOpenMobile, width } = useSidebar();
  const state = open ? "expanded" : "collapsed";
  if (isMobile) {
    return (
      <SidebarSheet open={openMobile} onOpenChange={setOpenMobile} {...props}>
        {children}
      </SidebarSheet>
    );
  }

  return (
    <div
      className="group peer block text-sidebar-foreground"
      data-collapsible={open ? "" : "offcanvas"}
      data-collapsible-mode="offcanvas"
      inert={!open}
      data-side="left"
      data-slot="sidebar"
      data-state={state}
      data-variant="sidebar"
    >
      <div
        className="relative w-(--sidebar-width) bg-transparent group-data-[collapsible=offcanvas]:w-0"
        data-slot="sidebar-gap"
      />
      <div
        className={cn(
          "fixed inset-y-0 left-0 z-10 h-svh w-(--sidebar-width) group-data-[collapsible=offcanvas]:left-[calc(var(--sidebar-width)*-1)] flex group-data-[side=left]:border-r",
          className,
        )}
        data-slot="sidebar-container"
        {...props}
      >
        <div
          className="flex h-full w-full flex-col bg-sidebar surface-grain"
          data-sidebar="sidebar"
          data-slot="sidebar-inner"
        >
          {children}
        </div>
        {open ? (
          <ResizeHandle
            edge="right"
            handlers={width.handlers}
            label="Resize sidebar"
            tabIndex={0}
            onKeyDown={width.onKeyDown}
            onDoubleClick={width.reset}
            aria-valuenow={width.width}
            aria-valuemin={width.minWidth}
            aria-valuemax={width.maxWidth}
          />
        ) : null}
      </div>
    </div>
  );
}

export { Sidebar };
