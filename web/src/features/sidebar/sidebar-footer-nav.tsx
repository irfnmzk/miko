import { BotIcon, MessagesSquareIcon } from "lucide-react";
import type { ReactNode } from "react";

import { SidebarMenu } from "~/components/ui/sidebar-menu";
import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { SidebarMenuItem } from "~/components/ui/sidebar-menu-item";
import { type SidebarView, showSidebarView } from "~/state/sidebar-view-store";

function FooterEntry({
  icon,
  label,
  onClick,
}: {
  icon: ReactNode;
  label: string;
  onClick: () => void;
}) {
  return (
    <SidebarMenuItem>
      <SidebarMenuButton size="sm" type="button" onClick={onClick}>
        {icon}
        <span className="min-w-0 flex-1 truncate">{label}</span>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}

export function SidebarFooterNav({ view }: { view: SidebarView }) {
  return (
    <nav
      aria-label="Sidebar views"
      className="shrink-0 border-t border-sidebar-border/60 p-(--sidebar-content-inset)"
    >
      <SidebarMenu className="gap-px">
        {view === "bots" ? null : (
          <FooterEntry icon={<BotIcon />} label="Bots" onClick={() => showSidebarView("bots")} />
        )}
        {view === "sessions" ? null : (
          <FooterEntry
            icon={<MessagesSquareIcon />}
            label="Sessions"
            onClick={() => showSidebarView("sessions")}
          />
        )}
      </SidebarMenu>
    </nav>
  );
}
