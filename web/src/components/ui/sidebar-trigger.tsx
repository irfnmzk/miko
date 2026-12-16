import { ChevronLeftIcon, PanelLeftCloseIcon, PanelLeftIcon } from "lucide-react";
import { Link } from "@tanstack/react-router";
import type * as React from "react";

import { Button } from "~/components/ui/button";
import { useSidebar } from "~/components/ui/sidebar-context";
import { cn } from "~/lib/utils";

function SidebarTrigger({
  className,
  backBotId = null,
  ...props
}: React.ComponentProps<typeof Button> & { backBotId?: string | null }) {
  const { open: openOnDesktop, isMobile, openMobile, toggleSidebar } = useSidebar();
  const open = isMobile ? openMobile : openOnDesktop;
  if (isMobile) {
    if (openMobile) return null;
    return (
      <Button
        className={cn("size-[var(--workspace-titlebar-control-size)]!", className)}
        data-sidebar="trigger"
        data-slot="sidebar-trigger"
        render={
          backBotId === null ? (
            <Link to="/" />
          ) : (
            <Link to="/bots/$botId" params={{ botId: backBotId }} />
          )
        }
        size="icon"
        variant="ghost"
        aria-label={backBotId === null ? "Back to chats" : "Back to main chat"}
      >
        <ChevronLeftIcon className="size-5" />
      </Button>
    );
  }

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
