import { UsersIcon } from "lucide-react";

import { BotAvatar } from "~/features/bots/bot-avatar";
import { useBot } from "~/state/bots-store";

export function MentionMenuAvatar({ botId }: { botId: string }) {
  const bot = useBot(botId);
  if (bot === null) return <UsersIcon aria-hidden className="size-4 shrink-0" />;
  return <BotAvatar bot={bot} className="size-4 shrink-0" />;
}
