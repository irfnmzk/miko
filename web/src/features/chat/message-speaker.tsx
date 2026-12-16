import { Link } from "@tanstack/react-router";

import { BotAvatar } from "~/features/bots/bot-avatar";
import { useBotOwnerLabel } from "~/features/members/use-bot-owner-label";
import { useBot } from "~/state/bots-store";

export function MessageSpeaker({ botId }: { botId: string }) {
  const bot = useBot(botId);
  const ownerLabel = useBotOwnerLabel(bot);
  if (bot === null) {
    return <p className="mb-0.5 text-xs font-medium text-muted-foreground">A removed bot</p>;
  }
  if (ownerLabel !== null) {
    return (
      <p className="mb-0.5 flex w-fit min-w-0 items-center gap-1.5 text-xs font-medium text-foreground">
        <BotAvatar bot={bot} className="size-5" />
        <span className="min-w-0 truncate" dir="auto">
          {bot.name}
        </span>
        <span className="shrink-0 text-muted-foreground">{ownerLabel}</span>
      </p>
    );
  }
  return (
    <Link
      to="/bots/$botId"
      params={{ botId: bot.id }}
      className="mb-0.5 flex w-fit min-w-0 items-center gap-1.5 text-xs font-medium text-foreground hover:underline"
    >
      <BotAvatar bot={bot} className="size-5" />
      <span className="min-w-0 truncate" dir="auto">
        {bot.name}
      </span>
    </Link>
  );
}
