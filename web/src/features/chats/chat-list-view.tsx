import { DndContext, DragOverlay } from "@dnd-kit/core";

import { BotList } from "~/features/bots/bot-list";
import { ChatDragPreview } from "~/features/chats/chat-drag-preview";
import { ChatEntryRows } from "~/features/chats/chat-entry-rows";
import { ChatGroupDrop } from "~/features/chats/chat-group-drop";
import { ChatHeading } from "~/features/chats/chat-heading";
import { needsOtherHeading } from "~/features/chats/chat-list";
import { otherGroupId, pinnedGroupId, sectionGroupId } from "~/features/chats/chat-order";
import { SectionHeading } from "~/features/chats/section-heading";
import { chatCollisions, useChatDrag } from "~/features/chats/use-chat-drag";
import type { SidebarChats } from "~/features/chats/use-sidebar-chats";

function emptyLabel(chats: SidebarChats): string {
  if (!chats.loaded) return "";
  return chats.filtering ? "No chats found" : "No chats yet";
}

export function ChatListView({ chats }: { chats: SidebarChats }) {
  const drag = useChatDrag(chats.list);
  const { list } = drag;
  const isEmpty =
    chats.shared.length === 0 &&
    list.pinned.length === 0 &&
    list.sections.length === 0 &&
    list.other.length === 0;
  if (isEmpty) {
    return (
      <p role="status" className="px-2 py-6 text-center text-xs text-sidebar-muted-foreground">
        {emptyLabel(chats)}
      </p>
    );
  }
  return (
    <div className="flex flex-col gap-0.5">
      <DndContext
        sensors={drag.sensors}
        collisionDetection={chatCollisions}
        onDragStart={drag.onDragStart}
        onDragOver={drag.onDragOver}
        onDragEnd={drag.onDragEnd}
        onDragCancel={drag.onDragCancel}
      >
        {list.pinned.length > 0 ? (
          <ChatGroupDrop groupId={pinnedGroupId}>
            <ChatHeading label="Pinned" />
            <ChatEntryRows entries={list.pinned} chats={chats} />
          </ChatGroupDrop>
        ) : null}
        {list.sections.map((part) => {
          const open = chats.isOpen(part.section.id);
          return (
            <ChatGroupDrop key={part.section.id} groupId={sectionGroupId(part.section.id)}>
              <SectionHeading section={part.section} open={open} />
              {open ? <ChatEntryRows entries={part.entries} chats={chats} /> : null}
              {open && part.entries.length === 0 ? (
                <p className="px-2 pb-1 text-xs text-sidebar-muted-foreground/70">
                  Drag chats here
                </p>
              ) : null}
            </ChatGroupDrop>
          );
        })}
        <ChatGroupDrop groupId={otherGroupId}>
          {list.other.length > 0 && needsOtherHeading(list) ? <ChatHeading label="Other" /> : null}
          <ChatEntryRows entries={list.other} chats={chats} />
        </ChatGroupDrop>
        <DragOverlay>
          {drag.activeBot ? (
            <ChatDragPreview bot={drag.activeBot} unread={chats.isBotUnread(drag.activeBot.id)} />
          ) : null}
        </DragOverlay>
      </DndContext>
      {chats.shared.length > 0 ? (
        <>
          <ChatHeading label="Shared with you" />
          <BotList
            bots={chats.shared}
            activeBotId={chats.activeBotId}
            isUnread={chats.isBotUnread}
            emptyLabel="No shared bots"
          />
        </>
      ) : null}
    </div>
  );
}
