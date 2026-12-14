import type { Bot } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { BotRowIndicator } from "~/features/bots/bot-row-indicator";
import { GroupMemberMenu } from "~/features/groups/group-member-menu";

export function GroupMemberRow({
  bot,
  status,
  canRemove,
  onRemove,
}: {
  bot: Bot;
  status: string;
  canRemove: boolean;
  onRemove: () => void;
}) {
  return (
    <li className="flex h-12 min-w-0 items-center gap-2.5">
      <BotAvatar bot={bot} className="size-8" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm text-foreground" dir="auto">
          {bot.name}
        </span>
        <span className="truncate text-xs text-muted-foreground">{status}</span>
      </span>
      <BotRowIndicator running={bot.running} unread={false} needsYou={bot.needsYou} />
      <GroupMemberMenu bot={bot} canRemove={canRemove} onRemove={onRemove} />
    </li>
  );
}
