import { BotIcon, HammerIcon } from "lucide-react";
import type { ReactNode } from "react";

import { cn } from "~/lib/utils";
import { type SidebarView, showSidebarView } from "~/state/sidebar-view-store";

function Tab({
  icon,
  label,
  active,
  onClick,
}: {
  icon: ReactNode;
  label: string;
  active: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      aria-current={active ? "page" : undefined}
      onClick={onClick}
      className={cn(
        "flex min-h-12 flex-1 cursor-pointer flex-col items-center justify-center gap-0.5 text-xs font-medium outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring [&_svg]:size-5",
        active ? "text-sidebar-foreground" : "text-sidebar-muted-foreground",
      )}
    >
      {icon}
      {label}
    </button>
  );
}

export function MobileTabBar({ view }: { view: SidebarView }) {
  return (
    <nav
      aria-label="Sidebar views"
      className="flex shrink-0 border-t border-border/60 bg-background"
    >
      <Tab
        icon={<BotIcon />}
        label="Bots"
        active={view !== "build"}
        onClick={() => showSidebarView("bots")}
      />
      <Tab
        icon={<HammerIcon />}
        label="Build"
        active={view === "build"}
        onClick={() => showSidebarView("build")}
      />
    </nav>
  );
}
