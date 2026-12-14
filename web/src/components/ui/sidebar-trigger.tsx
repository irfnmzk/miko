import { PanelLeftCloseIcon, PanelLeftIcon } from "lucide-react";
import type * as React from "react";

import { Button } from "~/components/ui/button";
import { useSidebar } from "~/components/ui/sidebar-context";
import { cn } from "~/lib/utils";

function SidebarTrigger({ className, ...props }: React.ComponentProps<typeof Button>) {
  const { open: openOnDesktop, isMobile, openMobile, toggleSidebar } = useSidebar();
  const open = isMobile ? openMobile : openOnDesktop;

  return (
    <Button
      className={cn(
        "size-[var(--workspace-titlebar-control-size)]! [-webkit-app-region:no-drag]",
        className,
      )}
      data-sidebar="trigger"
      data-slot="sidebar-trigger"
      aria-pressed={open}
      onClick={toggleSidebar}
      size="icon"
      variant="ghost"
      {...props}
    >
      {open ? <PanelLeftCloseIcon className="size-4" /> : <PanelLeftIcon className="size-4" />}
      <span className="sr-only">Toggle Sidebar</span>
    </Button>
  );
}

export { SidebarTrigger };
