import type { Bot } from "~/api/types";
import { BotRow } from "~/features/bots/bot-row";

export function BotList({
  bots,
  activeBotId,
  isUnread,
  emptyLabel,
}: {
  bots: Bot[];
  activeBotId: string | null;
  isUnread: (botId: string) => boolean;
  emptyLabel: string;
}) {
  if (bots.length === 0) {
    return (
      <p role="status" className="px-2 py-6 text-center text-xs text-sidebar-muted-foreground">
        {emptyLabel}
      </p>
    );
  }
  return (
    <ul role="presentation" className="relative flex flex-col gap-0.5">
      {bots.map((bot) => (
        <BotRow
          key={bot.id}
          bot={bot}
          isActive={bot.id === activeBotId}
          unread={isUnread(bot.id)}
        />
      ))}
    </ul>
  );
}
