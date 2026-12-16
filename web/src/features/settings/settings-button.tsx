import { SettingsIcon } from "lucide-react";

import { useSidebar } from "~/components/ui/sidebar-context";
import { CreditsLeft } from "~/features/members/credits-left";
import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { attentionCount, useConnectionsStore } from "~/state/connections-store";
import { openSettings } from "~/state/settings-store";

function AttentionDot({ count }: { count: number }) {
  if (count === 0) return null;
  return (
    <span
      aria-label={`${count} connections need attention`}
      className="size-2 rounded-full bg-warning"
    />
  );
}

export function SettingsButton() {
  const { isMobile } = useSidebar();
  const attention = attentionCount(useConnectionsStore((state) => state.connections));
  if (isMobile) return null;
  return (
    <div className="shrink-0 border-t border-sidebar-border p-2">
      <CreditsLeft />
      <SidebarMenuButton type="button" onClick={() => openSettings()}>
        <SettingsIcon />
        <span className="flex-1">Settings</span>
        <AttentionDot count={attention} />
      </SidebarMenuButton>
    </div>
  );
}

export function SettingsHeaderButton() {
  const attention = attentionCount(useConnectionsStore((state) => state.connections));
  return (
    <button
      type="button"
      aria-label="Settings"
      onClick={() => openSettings()}
      className="relative flex size-10 cursor-pointer items-center justify-center rounded-full text-sidebar-foreground outline-none hover:bg-sidebar-row-hover focus-visible:ring-2 focus-visible:ring-ring active:bg-sidebar-row-hover"
    >
      <SettingsIcon className="size-5" />
      <span className="absolute top-2 right-2">
        <AttentionDot count={attention} />
      </span>
    </button>
  );
}
