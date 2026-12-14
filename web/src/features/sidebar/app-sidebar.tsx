import { Sidebar } from "~/components/ui/sidebar";
import { BotsSidebarContent } from "~/features/bots/bots-sidebar-content";
import { SessionsSidebarContent } from "~/features/sidebar/sessions-sidebar-content";
import { SidebarBrandHeader } from "~/features/sidebar/sidebar-brand-header";
import { SidebarFooterNav } from "~/features/sidebar/sidebar-footer-nav";
import { useCloseSidebarOnNavigate } from "~/features/sidebar/use-close-sidebar-on-navigate";
import { type SidebarView, useSidebarViewStore } from "~/state/sidebar-view-store";

const viewLabels: Record<SidebarView, string> = {
  bots: "Bots",
  sessions: "Sessions",
  "hidden-bots": "Hidden bots",
};

function SidebarViewContent({ view }: { view: SidebarView }) {
  if (view === "sessions") return <SessionsSidebarContent />;
  return <BotsSidebarContent key={view} hidden={view === "hidden-bots"} />;
}

export function AppSidebar() {
  const view = useSidebarViewStore((state) => state.view);
  useCloseSidebarOnNavigate();

  return (
    <Sidebar data-app-sidebar="" role="navigation" aria-label={viewLabels[view]}>
      <SidebarBrandHeader />
      <SidebarViewContent view={view} />
      <SidebarFooterNav view={view} />
    </Sidebar>
  );
}
