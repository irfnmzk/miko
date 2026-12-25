import type { Bot } from "~/api/types";
import { BotRow } from "~/features/bots/bot-row";

export function ChatDragPreview({ bot, unread }: { bot: Bot; unread: boolean }) {
  return (
    <ul
      role="presentation"
      className="flex cursor-grabbing flex-col rounded-lg bg-sidebar shadow-lg"
    >
      <BotRow bot={bot} isActive={false} unread={unread} />
    </ul>
  );
}
