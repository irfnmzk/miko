import { SettingsIcon } from "lucide-react";

import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { attentionCount, useConnectionsStore } from "~/state/connections-store";
import { openSettings } from "~/state/settings-store";

export function SettingsButton() {
  const attention = attentionCount(useConnectionsStore((state) => state.connections));
  return (
    <div className="shrink-0 border-t border-sidebar-border p-2">
      <SidebarMenuButton type="button" onClick={() => openSettings()}>
        <SettingsIcon />
        <span className="flex-1">Settings</span>
        {attention > 0 ? (
          <span
            aria-label={`${attention} connections need attention`}
            className="size-2 rounded-full bg-warning"
          />
        ) : null}
      </SidebarMenuButton>
    </div>
  );
}
