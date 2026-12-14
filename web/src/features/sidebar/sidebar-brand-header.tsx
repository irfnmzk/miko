import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { useSidebar } from "~/components/ui/sidebar-context";

export function SidebarBrandHeader({ title, action }: { title: string; action?: ReactNode }) {
  const { isMobile } = useSidebar();
  if (isMobile) {
    return (
      <div className="flex shrink-0 items-center justify-between gap-2 pt-3 pr-2 pb-2 pl-4">
        <h1 className="text-2xl font-semibold tracking-tight text-sidebar-foreground">{title}</h1>
        {action}
      </div>
    );
  }
  return (
    <div className="relative flex h-[var(--workspace-topbar-height)] shrink-0 flex-row items-center gap-2 pr-3">
      <div className="relative z-10 flex h-8 min-w-0 flex-1 flex-wrap content-start items-center gap-x-2 overflow-hidden py-0.5">
        <div className="flex shrink-0 items-center gap-1">
          <Link
            aria-label="miko home"
            className="relative z-10 ml-[var(--workspace-titlebar-content-left)] flex h-7 w-fit min-w-0 shrink-0 items-center overflow-hidden rounded-md text-foreground outline-hidden ring-ring focus-visible:ring-2 focus-visible:ring-inset"
            to="/"
          >
            <span className="inline-flex min-w-0 items-baseline gap-1 text-sm font-medium tracking-tight">
              <span className="truncate [text-box:trim-both_cap_alphabetic] supports-[text-box:trim-both_cap_alphabetic]:py-1">
                miko
              </span>
            </span>
          </Link>
        </div>
      </div>
    </div>
  );
}
