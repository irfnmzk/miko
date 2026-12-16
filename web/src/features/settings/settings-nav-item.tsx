import type { ReactNode } from "react";

import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { SidebarMenuItem } from "~/components/ui/sidebar-menu-item";
import {
  type SettingsSection,
  showSettingsSection,
  useSettingsStore,
} from "~/state/settings-store";

export function SettingsNavItem({
  section,
  icon,
  label,
  badge,
}: {
  section: SettingsSection;
  icon: ReactNode;
  label: string;
  badge: number;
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
