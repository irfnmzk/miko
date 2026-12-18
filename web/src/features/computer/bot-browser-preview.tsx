import { Maximize2Icon } from "lucide-react";

import type { Bot } from "~/api/types";
import { browserStatusLabel } from "~/features/computer/browser-state";
import { BrowserClosedRow } from "~/features/computer/browser-closed-row";
import { BrowserPicture } from "~/features/computer/browser-picture";
import { BrowserStatusLabel } from "~/features/computer/browser-status-label";
import { useBotBrowser } from "~/features/computer/use-bot-browser";
import { openBotComputer } from "~/state/bot-computer-store";

export function BotBrowserPreview({ bot }: { bot: Bot }) {
  const browser = useBotBrowser(bot.id);
  const { state } = browser;

  if (state.closed) {
    return <BrowserClosedRow botId={bot.id} onStarted={browser.reconnectNow} />;
  }

  return (
    <button
      type="button"
      onClick={() => openBotComputer(bot.id)}
      aria-label={`Open ${bot.name}'s browser`}
      className="group relative aspect-[16/10] w-full cursor-pointer overflow-hidden rounded-lg border border-border bg-muted outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <BrowserPicture frame={state.frame} />
      <BrowserStatusLabel label={browserStatusLabel(browser.status, state)} />
      <span className="absolute right-2 bottom-2 flex items-center gap-1 rounded-full bg-background/90 px-2 py-1 text-xs text-foreground opacity-0 shadow-sm transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
        <Maximize2Icon className="size-3" />
        Open
      </span>
    </button>
  );
}
