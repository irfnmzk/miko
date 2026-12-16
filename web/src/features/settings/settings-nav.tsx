import { InfoIcon, KeyRoundIcon, LaptopIcon, PlugIcon, ServerIcon } from "lucide-react";
import type { ReactNode } from "react";

import { SidebarMenu } from "~/components/ui/sidebar-menu";
import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { SidebarMenuItem } from "~/components/ui/sidebar-menu-item";
import { attentionCount, useConnectionsStore } from "~/state/connections-store";
import {
  type SettingsSection,
  showSettingsSection,
  useSettingsStore,
} from "~/state/settings-store";

function NavItem({
  section,
  icon,
  label,
  badge = 0,
}: {
  section: SettingsSection;
  icon: ReactNode;
  label: string;
  badge?: number;
}) {
  const active = useSettingsStore((state) => state.section) === section;
  return (
    <SidebarMenuItem>
      <SidebarMenuButton
        aria-current={active ? "page" : undefined}
        isActive={active}
        onClick={() => showSettingsSection(section)}
      >
        {icon}
        <span className="flex-1 truncate max-md:sr-only">{label}</span>
        {badge > 0 ? (
          <span
            aria-label={`${badge} need attention`}
            className="size-2 shrink-0 rounded-full bg-warning"
          />
        ) : null}
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}

export function SettingsNav() {
  const attention = attentionCount(useConnectionsStore((state) => state.connections));
  return (
    <nav
      aria-label="Settings sections"
      className="flex w-60 shrink-0 flex-col border-e bg-sidebar p-2 pt-3 text-sidebar-foreground max-md:w-14"
    >
      <SidebarMenu>
        <NavItem section="connections" icon={<PlugIcon />} label="Connections" badge={attention} />
        <NavItem section="computers" icon={<ServerIcon />} label="Computers" />
        <NavItem section="providers" icon={<KeyRoundIcon />} label="Providers" />
        <NavItem section="devices" icon={<LaptopIcon />} label="Devices" />
        <NavItem section="about" icon={<InfoIcon />} label="About" />
      </SidebarMenu>
    </nav>
  );
}
