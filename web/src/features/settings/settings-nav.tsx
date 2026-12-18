import { SidebarMenu } from "~/components/ui/sidebar-menu";
import { SettingsNavItem } from "~/features/settings/settings-nav-item";
import { visibleSettingsSections } from "~/features/settings/settings-sections";
import { attentionCount, useConnectionsStore } from "~/state/connections-store";
import { useHosting, useIsOwner } from "~/state/me-store";

export function SettingsNav() {
  const attention = attentionCount(useConnectionsStore((state) => state.connections));
  const sections = visibleSettingsSections(useIsOwner(), useHosting());
  return (
    <nav
      aria-label="Settings sections"
      className="flex w-60 shrink-0 flex-col border-e bg-sidebar p-2 pt-3 text-sidebar-foreground max-md:w-14"
    >
      <SidebarMenu>
        {sections.map(({ section, label, icon: Icon }) => (
          <SettingsNavItem
            key={section}
            section={section}
            icon={<Icon />}
            label={label}
            badge={section === "connections" ? attention : 0}
          />
        ))}
      </SidebarMenu>
    </nav>
  );
}
