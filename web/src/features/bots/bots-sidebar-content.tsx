import { ContextMenu } from "@base-ui/react/context-menu";

import { ContextMenuPopup } from "~/components/ui/context-menu-popup";
import { SidebarContent } from "~/components/ui/sidebar-content";
import { SidebarGroup } from "~/components/ui/sidebar-group";
import { BotList } from "~/features/bots/bot-list";
import { BotsSidebarMenuItems } from "~/features/bots/bots-sidebar-menu-items";
import { useSidebarBots } from "~/features/bots/use-sidebar-bots";
import { ChatListView } from "~/features/chats/chat-list-view";
import { TagTabs } from "~/features/chats/tag-tabs";
import { useSidebarChats } from "~/features/chats/use-sidebar-chats";
import { NewChatHeaderMenu } from "~/features/sidebar/new-chat-header-menu";
import { SidebarSearchHeader } from "~/features/sidebar/sidebar-search-header";

function ChatsSidebarContent() {
  const chats = useSidebarChats();

  return (
    <SidebarContent
      className="min-h-full"
      fixedHeader={
        <SidebarGroup className="z-[1]">
          <SidebarSearchHeader
            query={chats.query}
            onQueryChange={chats.setQuery}
            searchLabel="Search chats"
          >
            <NewChatHeaderMenu />
          </SidebarSearchHeader>
          <TagTabs tags={chats.tags} selected={chats.tag} onSelect={chats.setTag} />
        </SidebarGroup>
      }
    >
      <ContextMenu.Root>
        <ContextMenu.Trigger render={<SidebarGroup className="flex-1" role="presentation" />}>
          <ChatListView chats={chats} />
        </ContextMenu.Trigger>
        <ContextMenuPopup>
          <BotsSidebarMenuItems hidden={false} hiddenCount={chats.hiddenCount} />
        </ContextMenuPopup>
      </ContextMenu.Root>
    </SidebarContent>
  );
}

function HiddenBotsSidebarContent() {
  const sidebarBots = useSidebarBots();

  return (
    <SidebarContent
      className="min-h-full"
      fixedHeader={
        <SidebarGroup className="z-[1]">
          <SidebarSearchHeader
            query={sidebarBots.query}
            onQueryChange={sidebarBots.setQuery}
            searchLabel="Search hidden bots"
          >
            {null}
          </SidebarSearchHeader>
          <p className="px-2 pt-2 text-xs font-medium text-sidebar-muted-foreground">Hidden bots</p>
        </SidebarGroup>
      }
    >
      <ContextMenu.Root>
        <ContextMenu.Trigger render={<SidebarGroup className="flex-1" role="presentation" />}>
          <BotList
            bots={sidebarBots.hidden}
            activeBotId={sidebarBots.activeBotId}
            isUnread={sidebarBots.isUnread}
            emptyLabel="No hidden bots"
          />
        </ContextMenu.Trigger>
        <ContextMenuPopup>
          <BotsSidebarMenuItems hidden hiddenCount={sidebarBots.hiddenCount} />
        </ContextMenuPopup>
      </ContextMenu.Root>
    </SidebarContent>
  );
}

export function BotsSidebarContent({ hidden }: { hidden: boolean }) {
  return hidden ? <HiddenBotsSidebarContent /> : <ChatsSidebarContent />;
}
