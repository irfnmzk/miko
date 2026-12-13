import { FolderPlusIcon, SquarePenIcon } from "lucide-react";

import { SidebarContent } from "~/components/ui/sidebar-content";
import { SidebarGroup } from "~/components/ui/sidebar-group";
import { useOpenDraft } from "~/features/drafts/use-open-draft";
import { openAddProjectDialog } from "~/features/projects/add-project-dialog-store";
import { SessionList } from "~/features/sidebar/session-list";
import { SidebarHeaderIconButton } from "~/features/sidebar/sidebar-header-icon-button";
import { SidebarSearchHeader } from "~/features/sidebar/sidebar-search-header";
import { useSidebarSessions } from "~/features/sidebar/use-sidebar-sessions";
import { useNow } from "~/lib/use-now";

export function SessionsSidebarContent() {
  const sidebarSessions = useSidebarSessions();
  const nowMs = useNow(60_000);
  const openDraft = useOpenDraft();

  return (
    <SidebarContent
      className="min-h-full"
      fixedHeader={
        <SidebarGroup className="z-[1]">
          <SidebarSearchHeader
            query={sidebarSessions.query}
            onQueryChange={sidebarSessions.setQuery}
            searchLabel="Search sessions"
          >
            <SidebarHeaderIconButton label="Add project" onClick={openAddProjectDialog}>
              <FolderPlusIcon />
            </SidebarHeaderIconButton>
            <SidebarHeaderIconButton label="New session" onClick={openDraft}>
              <SquarePenIcon />
            </SidebarHeaderIconButton>
          </SidebarSearchHeader>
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
  );
}
