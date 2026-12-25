import { ArrowDownLeftIcon, ArrowUpRightIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { botMessageLabel } from "~/features/chat/bot-message-label";
import { useBotsStore } from "~/state/bots-store";
import { toggleBotMessageRow, useChatRowStateStore } from "~/state/chat-row-state-store";

export function BotMessageRow({ item }: { item: Item }) {
  const bots = useBotsStore((state) => state.bots);
  const expanded = useChatRowStateStore((state) => state.expandedBotMessages[item.id] === true);
  const label = botMessageLabel(
    item.botMessage,
    (botId) => bots.find((bot) => bot.id === botId)?.name,
  );
  const Icon = label.incoming ? ArrowDownLeftIcon : ArrowUpRightIcon;
  return (
    <button
      type="button"
      className="flex w-full min-w-0 items-start gap-1.5 px-1 text-left text-xs text-muted-foreground"
      aria-expanded={expanded}
      onClick={() => toggleBotMessageRow(item.id)}
    >
      <Icon aria-hidden className="mt-0.5 size-3.5 shrink-0" />
      <p
        className={expanded ? "min-w-0 wrap-anywhere" : "line-clamp-2 min-w-0 wrap-anywhere"}
        dir="auto"
      >
        <span className="font-medium text-foreground">{label.from}</span> {label.joiner}{" "}
        <span className="font-medium text-foreground">{label.to}</span>: {item.text}
      </p>
    </button>
  );
}
