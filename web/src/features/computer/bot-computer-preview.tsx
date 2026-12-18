import { Maximize2Icon } from "lucide-react";

import type { Bot } from "~/api/types";
import { ComputerAwake, ComputerOnPC } from "~/api/types";
import { BotBrowserPreview } from "~/features/computer/bot-browser-preview";
import { BotScreenView } from "~/features/computer/bot-screen-view";
import { ComputerSleepingRow } from "~/features/computer/computer-sleeping-row";
import { openBotComputer, useBotComputerStore } from "~/state/bot-computer-store";

export function BotComputerPreview({ bot }: { bot: Bot }) {
  const openFullWindow = useBotComputerStore((state) => state.openBotId === bot.id);
  const onPC = bot.computer === ComputerOnPC;
  if (onPC && !openFullWindow) {
    return <BotBrowserPreview bot={bot} />;
  }
  if (!onPC && bot.computer !== ComputerAwake) {
    return <ComputerSleepingRow bot={bot} />;
  }

  return (
    <button
      type="button"
      onClick={() => openBotComputer(bot.id)}
      aria-label={`Open ${bot.name}'s computer`}
      className="group relative aspect-[16/10] w-full cursor-pointer overflow-hidden rounded-lg border border-border bg-muted outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      {openFullWindow ? (
        <span className="absolute inset-0 flex items-center justify-center text-xs text-muted-foreground">
          Open in full window
        </span>
      ) : (
        <span className="pointer-events-none absolute inset-0">
          <BotScreenView botId={bot.id} control={false} />
        </span>
      )}
      <span className="absolute right-2 bottom-2 flex items-center gap-1 rounded-full bg-background/90 px-2 py-1 text-xs text-foreground opacity-0 shadow-sm transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
        <Maximize2Icon className="size-3" />
        Open
      </span>
    </button>
  );
}
