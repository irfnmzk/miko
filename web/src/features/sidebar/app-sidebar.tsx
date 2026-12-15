import { Sidebar } from "~/components/ui/sidebar";
import { BotsSidebarContent } from "~/features/bots/bots-sidebar-content";
import { SidebarBrandHeader } from "~/features/sidebar/sidebar-brand-header";
import { NewChatButton } from "~/features/sidebar/new-chat-button";
import { SettingsButton, SettingsHeaderButton } from "~/features/settings/settings-button";
import { useCloseSidebarOnNavigate } from "~/features/sidebar/use-close-sidebar-on-navigate";
import { type SidebarView, useSidebarViewStore } from "~/state/sidebar-view-store";

const viewLabels: Record<SidebarView, string> = {
  bots: "Bots",
  "hidden-bots": "Hidden bots",
};

export function AppSidebar() {
  const view = useSidebarViewStore((state) => state.view);
  useCloseSidebarOnNavigate();

  return (
    <Sidebar data-app-sidebar="" role="navigation" aria-label={viewLabels[view]}>
      <SidebarBrandHeader
        title={viewLabels[view]}
        action={
          <div className="flex items-center">
            <SettingsHeaderButton />
            {view === "bots" ? <NewChatButton /> : null}
          </div>
        }
      />
      <BotsSidebarContent key={view} hidden={view === "hidden-bots"} />
      <SettingsButton />
    </Sidebar>
  );
}
