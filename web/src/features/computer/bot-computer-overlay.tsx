import { Minimize2Icon, MousePointerClickIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { ComputerAwake, ComputerOnPC } from "~/api/types";
import { Button } from "~/components/ui/button";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { BotBrowserPane } from "~/features/computer/bot-browser-pane";
import { BotScreenView } from "~/features/computer/bot-screen-view";
import { ComputerSleeping } from "~/features/computer/computer-sleeping";
import { TakeoverAnswerButtons } from "~/features/computer/takeover-answer-buttons";
import { useEscapeToClose } from "~/features/computer/use-escape-to-close";
import { useHoldScreen } from "~/features/computer/use-hold-screen";
import { usePendingTakeover } from "~/features/computer/use-pending-takeover";
import {
  closeBotComputer,
  setBotComputerControl,
  useBotComputerStore,
} from "~/state/bot-computer-store";

export function BotComputerOverlay({ bot }: { bot: Bot }) {
  const control = useBotComputerStore((state) => state.control);
  const pendingTakeover = usePendingTakeover(bot);
  const onPC = bot.computer === ComputerOnPC;
  useEscapeToClose(closeBotComputer, onPC || !control);
  useHoldScreen(bot.id, control && !onPC);

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={`${bot.name}'s computer`}
      className="fixed inset-0 max-md:bottom-auto max-md:h-[var(--visual-viewport-height,100dvh)] z-60 flex flex-col bg-background"
    >
      <header
        className="flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center gap-2 border-b border-border px-3"
        data-window-drag
        data-window-controls-clearance
      >
        <BotAvatar bot={bot} className="size-6" />
        <h2 className="min-w-0 flex-1 truncate text-subheading text-foreground">
          {bot.name}
          <span className="text-muted-foreground max-sm:hidden">
            {onPC ? " · Browser" : " · Computer"}
          </span>
        </h2>
        {pendingTakeover ? (
          <TakeoverAnswerButtons key={pendingTakeover.id} request={pendingTakeover} />
        ) : null}
        {onPC ? null : (
          <Button
            size="compact"
            variant={control ? "default" : "outline"}
            aria-pressed={control}
            onClick={() => setBotComputerControl(!control)}
          >
            <MousePointerClickIcon />
            <span className="max-sm:hidden">{control ? "Give back control" : "Take control"}</span>
            <span className="sm:hidden">{control ? "Give back" : "Control"}</span>
          </Button>
        )}
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Exit full view"
          title="Exit full view"
          className="shrink-0 [-webkit-app-region:no-drag]"
          onClick={closeBotComputer}
        >
          <Minimize2Icon className="size-4" />
        </Button>
      </header>
      <div className="relative min-h-0 flex-1 bg-muted">
        {onPC ? (
          <BotBrowserPane botId={bot.id} />
        ) : bot.computer === ComputerAwake ? (
          <BotScreenView botId={bot.id} control={control} />
        ) : (
          <ComputerSleeping bot={bot} className="absolute inset-0 rounded-none border-0" />
        )}
      </div>
    </div>
  );
}
