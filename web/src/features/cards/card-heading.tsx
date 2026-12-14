import { BotAvatar } from "~/features/bots/bot-avatar";
import { useBot } from "~/state/bots-store";

export function CardHeading({ botId }: { botId: string }) {
  const bot = useBot(botId);
  if (bot === null) return null;
  return (
    <div className="flex min-w-0 items-center gap-2">
      <BotAvatar bot={bot} className="size-6 shrink-0 rounded-md" />
      <span className="min-w-0 truncate text-sm font-medium text-muted-foreground">{bot.name}</span>
    </div>
  );
}
