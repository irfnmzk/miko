import type { Bot } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { moodOfBot } from "~/features/bots/mascot-mood";
import { rowBadgeOf } from "~/features/bots/row-badge";
import { RowBadgeIcon } from "~/features/bots/row-badge-icon";

export function BotRowAvatar({
  bot,
  unread,
  className,
}: {
  bot: Bot;
  unread: boolean;
  className?: string;
}) {
  const badge = rowBadgeOf({ running: bot.running, unread, needsYou: bot.needsYou });
  return (
    <span className="relative flex shrink-0">
      <BotAvatar bot={bot} mood={moodOfBot(bot)} className={className} />
      {badge === null ? null : <RowBadgeIcon badge={badge} className="absolute -end-1 -bottom-1" />}
    </span>
  );
}
