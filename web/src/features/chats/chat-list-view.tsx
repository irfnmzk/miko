import { BotList } from "~/features/bots/bot-list";
import { ChatEntryRows } from "~/features/chats/chat-entry-rows";
import { ChatHeading } from "~/features/chats/chat-heading";
import { needsOtherHeading } from "~/features/chats/chat-list";
import { SectionHeading } from "~/features/chats/section-heading";
import type { SidebarChats } from "~/features/chats/use-sidebar-chats";

function emptyLabel(chats: SidebarChats): string {
  if (!chats.loaded) return "";
  return chats.filtering ? "No chats found" : "No chats yet";
}

export function ChatListView({ chats }: { chats: SidebarChats }) {
  const { list } = chats;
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
      {list.pinned.length > 0 ? <ChatHeading label="Pinned" /> : null}
      <ChatEntryRows entries={list.pinned} chats={chats} />
      {list.sections.map((part) => {
        const open = chats.isOpen(part.section.id);
        return (
          <div key={part.section.id} className="flex flex-col gap-0.5">
            <SectionHeading section={part.section} open={open} />
            {open ? <ChatEntryRows entries={part.entries} chats={chats} /> : null}
            {open && part.entries.length === 0 ? (
              <p className="px-2 pb-1 text-xs text-sidebar-muted-foreground/70">
                Move chats here from their menu
              </p>
            ) : null}
          </div>
        );
      })}
      {list.other.length > 0 && needsOtherHeading(list) ? <ChatHeading label="Other" /> : null}
      <ChatEntryRows entries={list.other} chats={chats} />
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
