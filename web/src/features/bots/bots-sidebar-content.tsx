import { ContextMenu } from "@base-ui/react/context-menu";
import { PlusIcon } from "lucide-react";

import { ContextMenuPopup } from "~/components/ui/context-menu-popup";
import { SidebarContent } from "~/components/ui/sidebar-content";
import { SidebarGroup } from "~/components/ui/sidebar-group";
import { BotList } from "~/features/bots/bot-list";
import { BotsSidebarMenuItems } from "~/features/bots/bots-sidebar-menu-items";
import { GroupList } from "~/features/groups/group-list";
import { useSidebarBots } from "~/features/bots/use-sidebar-bots";
import { SidebarHeaderIconButton } from "~/features/sidebar/sidebar-header-icon-button";
import { SidebarSearchHeader } from "~/features/sidebar/sidebar-search-header";
import { openCreateBotDialog } from "~/state/bot-dialogs-store";

function emptyLabel(searching: boolean, loaded: boolean): string {
  if (!loaded) return "";
  return searching ? "No bots found" : "No bots yet";
}

export function BotsSidebarContent({ hidden }: { hidden: boolean }) {
  const sidebarBots = useSidebarBots();
  const searching = sidebarBots.query.length > 0;

  return (
    <SidebarContent
      className="min-h-full"
      fixedHeader={
        <SidebarGroup className="z-[1]">
          <SidebarSearchHeader
            query={sidebarBots.query}
            onQueryChange={sidebarBots.setQuery}
            searchLabel={hidden ? "Search hidden bots" : "Search bots"}
          >
            <SidebarHeaderIconButton
              label="New bot"
              onClick={openCreateBotDialog}
              className="max-md:hidden"
            >
              <PlusIcon />
            </SidebarHeaderIconButton>
          </SidebarSearchHeader>
          {hidden ? (
            <p className="px-2 pt-2 text-xs font-medium text-sidebar-muted-foreground">
              Hidden bots
            </p>
          ) : null}
        </SidebarGroup>
      }
    >
      <ContextMenu.Root>
        <ContextMenu.Trigger render={<SidebarGroup className="flex-1" role="presentation" />}>
          <BotList
            bots={hidden ? sidebarBots.hidden : sidebarBots.visible}
            activeBotId={sidebarBots.activeBotId}
            isUnread={sidebarBots.isUnread}
            emptyLabel={hidden ? "No hidden bots" : emptyLabel(searching, sidebarBots.botsLoaded)}
          />
          {hidden ? null : <GroupList query={sidebarBots.query} />}
        </ContextMenu.Trigger>
        <ContextMenuPopup>
          <BotsSidebarMenuItems hidden={hidden} hiddenCount={sidebarBots.hiddenCount} />
        </ContextMenuPopup>
      </ContextMenu.Root>
    </SidebarContent>
  );
}
