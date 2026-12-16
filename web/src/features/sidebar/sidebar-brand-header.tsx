import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { MikoLogo } from "~/components/icons/miko-logo";
import { useSidebar } from "~/components/ui/sidebar-context";
import { useWorkspaceSwitcher } from "~/features/sidebar/use-workspace-switcher";
import { WorkspaceSwitcher } from "~/features/sidebar/workspace-switcher";

const brandClassName =
  "relative z-10 ml-[calc(var(--sidebar-content-inset)+0.5rem)] flex h-7 w-fit min-w-0 shrink-0 cursor-pointer items-center overflow-hidden rounded-md text-foreground outline-hidden ring-ring focus-visible:ring-2 focus-visible:ring-inset";

export function SidebarBrandHeader({ title, action }: { title: string; action?: ReactNode }) {
  const { isMobile } = useSidebar();
  const switcher = useWorkspaceSwitcher();
  if (isMobile) {
    return (
      <div className="flex shrink-0 items-center justify-between gap-2 pt-3 pr-2 pb-2 pl-4">
        <h1 className="flex items-center gap-2 text-2xl font-semibold tracking-tight text-sidebar-foreground">
          <MikoLogo className="size-7 rounded-md" />
          {title}
        </h1>
        {action}
      </div>
    );
  }
  return (
    <div className="relative flex h-[var(--workspace-topbar-height)] shrink-0 flex-row items-center gap-2 pr-[calc(var(--workspace-titlebar-control-size)+0.75rem)]">
      <div className="relative z-10 flex h-8 min-w-0 flex-1 flex-wrap content-start items-center gap-x-2 overflow-hidden py-0.5">
        <div className="flex shrink-0 items-center gap-1">
          {switcher.switchable ? (
            <WorkspaceSwitcher className={brandClassName} />
          ) : (
            <Link aria-label={`${switcher.title} home`} className={brandClassName} to="/">
              <span className="inline-flex min-w-0 items-center gap-2 text-sm font-medium tracking-tight">
                <MikoLogo className="size-5 rounded-[5px]" />
                <span className="truncate [text-box:trim-both_cap_alphabetic] supports-[text-box:trim-both_cap_alphabetic]:py-1">
                  {switcher.title}
                </span>
              </span>
            </Link>
          )}
        </div>
      </div>
    </div>
  );
}
