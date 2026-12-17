import type { CSSProperties } from "react";

import type { Group } from "~/api/types";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { BotTitlebarControls } from "~/features/bots/bot-titlebar-controls";
import { ChatCanvas } from "~/features/chat/chat-canvas";
import { useElementHeight } from "~/features/chat/use-element-height";
import { GroupChatHeader } from "~/features/groups/group-chat-header";
import { GroupComposer } from "~/features/groups/group-composer";
import { GroupDetailsPanel } from "~/features/groups/group-details-panel";
import { SidePanelSlot } from "~/features/panel/side-panel-slot";
import { useSidePanelSlot } from "~/features/panel/use-side-panel-slot";
import { useGroupChat } from "~/features/groups/use-group-chat";
import { useBotDetailsStore } from "~/state/bot-details-store";

const chatColumnStyle: CSSProperties = {
  "--chat-header-height": "var(--workspace-topbar-height)",
};

export function GroupChat({ group }: { group: Group }) {
  const chat = useGroupChat(group);
  const composerOverlay = useElementHeight();
  const detailsOpen = useBotDetailsStore((state) => state.open);
  const panel = useSidePanelSlot(detailsOpen ? "details" : null);

  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <BotTitlebarControls />
        <div
          className="flex min-h-0 min-w-0 flex-1 flex-col overflow-clip"
          data-chat-column
          style={chatColumnStyle}
        >
          <GroupChatHeader group={group} members={chat.members} />
          <ChatCanvas
            sessionId={group.sessionId}
            session={chat.session}
            items={chat.items}
            itemsLoaded={chat.itemsLoaded}
            error={chat.error}
            composerOverlay={composerOverlay}
            showActivity={false}
            composer={
              <GroupComposer
                key={group.id}
                group={group}
                members={chat.members}
                items={chat.items}
              />
            }
          />
        </div>
        <SidePanelSlot phase={panel.phase} settle={panel.settle}>
          {panel.shownKey === null ? null : (
            <GroupDetailsPanel group={group} members={chat.members} />
          )}
        </SidePanelSlot>
      </div>
    </SidebarInset>
  );
}
