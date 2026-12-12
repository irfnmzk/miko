import { Sidebar } from "~/components/ui/sidebar";
import { SidebarContent } from "~/components/ui/sidebar-content";
import { SidebarGroup } from "~/components/ui/sidebar-group";
import { SessionList } from "~/features/sidebar/session-list";
import { SidebarBrandHeader } from "~/features/sidebar/sidebar-brand-header";
import { SidebarSearchHeader } from "~/features/sidebar/sidebar-search-header";
import { useCreateSession } from "~/features/sidebar/use-create-session";
import { useSidebarSessions } from "~/features/sidebar/use-sidebar-sessions";
import { useNow } from "~/lib/use-now";

export function AppSidebar() {
  const sidebarSessions = useSidebarSessions();
  const nowMs = useNow(60_000);
  const { createNewSession, creating } = useCreateSession();

  return (
    <Sidebar data-app-sidebar="" role="navigation" aria-label="Sessions">
      <SidebarBrandHeader />
      <SidebarContent
        className="min-h-full"
        fixedHeader={
          <SidebarGroup className="z-[1]">
            <SidebarSearchHeader
              query={sidebarSessions.query}
              onQueryChange={sidebarSessions.setQuery}
              creating={creating}
              onCreateSession={() => void createNewSession()}
            />
          </SidebarGroup>
        }
      >
        <SidebarGroup className="flex-1" role="presentation">
          <SessionList
            sections={sidebarSessions.sections}
            activeSessionId={sidebarSessions.activeSessionId}
            nowMs={nowMs}
            isSearching={sidebarSessions.query.length > 0}
            workingExpanded={sidebarSessions.workingExpanded}
            onToggleWorking={sidebarSessions.toggleWorking}
          />
        </SidebarGroup>
      </SidebarContent>
    </Sidebar>
  );
}
