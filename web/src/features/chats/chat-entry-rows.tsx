import { BotRow } from "~/features/bots/bot-row";
import { type ChatEntry, entryId } from "~/features/chats/chat-list";
import type { SidebarChats } from "~/features/chats/use-sidebar-chats";
import { GroupRow } from "~/features/groups/group-row";
import { SidebarThreadRows } from "~/features/threads/sidebar-thread-rows";

function ChatEntryRow({ entry, chats }: { entry: ChatEntry; chats: SidebarChats }) {
  if (entry.kind === "bot") {
    return (
      <>
        <BotRow
          bot={entry.bot}
          isActive={chats.isBotActive(entry.bot.id)}
          unread={chats.isBotUnread(entry.bot.id)}
        />
        <SidebarThreadRows botId={entry.bot.id} />
      </>
    );
  }
  const row = chats.groupRow(entry.group.id);
  if (row === null) return null;
  return (
    <GroupRow
      group={row.group}
      members={row.members}
      preview={row.preview}
      isActive={row.isActive}
      busy={row.busy}
    />
  );
}

export function ChatEntryRows({ entries, chats }: { entries: ChatEntry[]; chats: SidebarChats }) {
  if (entries.length === 0) return null;
  return (
    <ul role="presentation" className="relative flex flex-col gap-0.5">
      {entries.map((entry) => (
        <ChatEntryRow key={entryId(entry)} entry={entry} chats={chats} />
      ))}
    </ul>
  );
}
