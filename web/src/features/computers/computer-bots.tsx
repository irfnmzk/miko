import { useState } from "react";

import type { Bot } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { collapsedBotCount, visibleBots } from "~/features/computers/visible-bots";

const chipClassName =
  "flex min-w-0 items-center gap-1.5 rounded-full border border-border/60 bg-background/60 py-0.5 ps-0.5 pe-2 text-xs";

export function ComputerBots({ bots }: { bots: Bot[] }) {
  const [expanded, setExpanded] = useState(false);
  if (bots.length === 0) return null;
  const visible = visibleBots(bots, expanded);
  const expandable = bots.length > collapsedBotCount;

  return (
    <ul aria-label="Bots on this computer" className="mt-1.5 flex flex-wrap gap-1.5">
      {visible.shown.map((bot) => (
        <li key={bot.id} className={chipClassName}>
          <BotAvatar bot={bot} className="size-4" />
          <span className="truncate text-foreground">{bot.name}</span>
        </li>
      ))}
      {expandable ? (
        <li>
          <button
            type="button"
            className="rounded-full px-2 py-0.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground"
            onClick={() => setExpanded(!expanded)}
          >
            {expanded ? "Show less" : `+${visible.hidden} more`}
          </button>
        </li>
      ) : null}
    </ul>
  );
}
