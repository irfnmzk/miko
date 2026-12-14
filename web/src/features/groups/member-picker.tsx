import { CheckIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { cn } from "~/lib/utils";

export function MemberPicker({
  bots,
  selected,
  onToggle,
}: {
  bots: Bot[];
  selected: string[];
  onToggle: (botId: string) => void;
}) {
  if (bots.length === 0) {
    return <p className="text-xs text-muted-foreground">Create a bot first.</p>;
  }
  return (
    <ul className="flex max-h-64 flex-col gap-0.5 overflow-y-auto" aria-label="Bots">
      {bots.map((bot) => {
        const chosen = selected.includes(bot.id);
        return (
          <li key={bot.id}>
            <button
              type="button"
              aria-pressed={chosen}
              onClick={() => onToggle(bot.id)}
              className={cn(
                "flex h-9 w-full cursor-pointer items-center gap-2.5 rounded-md px-2 text-left text-sm hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                chosen ? "text-foreground" : "text-muted-foreground",
              )}
            >
              <BotAvatar bot={bot} className="size-6" />
              <span className="min-w-0 flex-1 truncate" dir="auto">
                {bot.name}
              </span>
              {chosen ? <CheckIcon aria-hidden className="size-4 shrink-0" /> : null}
            </button>
          </li>
        );
      })}
    </ul>
  );
}
