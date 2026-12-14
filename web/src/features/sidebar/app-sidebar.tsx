import { Sidebar } from "~/components/ui/sidebar";
import { useSidebar } from "~/components/ui/sidebar-context";
import { BotsSidebarContent } from "~/features/bots/bots-sidebar-content";
import { BuildSidebarContent } from "~/features/sidebar/build-sidebar-content";
import { SidebarBrandHeader } from "~/features/sidebar/sidebar-brand-header";
import { MobileTabBar } from "~/features/sidebar/mobile-tab-bar";
import { NewChatButton } from "~/features/sidebar/new-chat-button";
import { ModeSwitch } from "~/features/sidebar/mode-switch";
import { useCloseSidebarOnNavigate } from "~/features/sidebar/use-close-sidebar-on-navigate";
import { type SidebarView, useSidebarViewStore } from "~/state/sidebar-view-store";

const viewLabels: Record<SidebarView, string> = {
  bots: "Bots",
  build: "Build",
  "hidden-bots": "Hidden bots",
};

function SidebarViewContent({ view }: { view: SidebarView }) {
  if (view === "build") return <BuildSidebarContent />;
  return <BotsSidebarContent key={view} hidden={view === "hidden-bots"} />;
}

export function AppSidebar() {
  const view = useSidebarViewStore((state) => state.view);
  const { isMobile } = useSidebar();
  useCloseSidebarOnNavigate();

  return (
    <Sidebar data-app-sidebar="" role="navigation" aria-label={viewLabels[view]}>
      <SidebarBrandHeader
        title={viewLabels[view]}
        action={view === "bots" ? <NewChatButton /> : undefined}
      />
      {isMobile ? null : <ModeSwitch view={view} />}
      <SidebarViewContent view={view} />
      {isMobile ? <MobileTabBar view={view} /> : null}
    </Sidebar>
  );
}
