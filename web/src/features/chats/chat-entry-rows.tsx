import { BotRow } from "~/features/bots/bot-row";
import { type ChatEntry, entryId } from "~/features/chats/chat-list";
import type { SidebarChats } from "~/features/chats/use-sidebar-chats";
import { SidebarThreadRows } from "~/features/threads/sidebar-thread-rows";

function ChatEntryRow({ entry, chats }: { entry: ChatEntry; chats: SidebarChats }) {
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
