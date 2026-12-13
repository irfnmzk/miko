import { PanelRightIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";
import { toggleBotDetails } from "~/state/bot-details-store";

export function BotChatHeader({ bot, detailsOpen }: { bot: Bot; detailsOpen: boolean }) {
  return (
    <header
      data-chat-header
      className={cn(
        "relative flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center bg-background pl-(--workspace-gutter-start) pr-(--workspace-gutter-end)",
        collapsedSidebarTitlebarInsetClassName,
      )}
    >
      <div className="flex min-w-0 flex-1 items-center pr-12">
        <button
          type="button"
          onClick={toggleBotDetails}
          aria-label={`${bot.name} details`}
          aria-expanded={detailsOpen}
          className="flex min-w-0 cursor-pointer items-center gap-2 rounded-md py-1 pr-2 pl-1 text-left outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
        >
          <BotAvatar bot={bot} className="size-6" />
          <h2 className="min-w-0 truncate text-sm font-medium text-foreground" dir="auto">
            {bot.name}
          </h2>
        </button>
      </div>
      <div
        className="absolute top-[var(--workspace-controls-top)] right-[calc(env(safe-area-inset-right)+0.75rem)] z-50 flex h-[var(--workspace-topbar-height)] items-center"
        data-workspace-titlebar-controls
      >
        <LabeledTooltipTrigger
          render={<span className="flex shrink-0" />}
          label="Details"
          side="bottom"
        >
          <Toggle
            className="shrink-0"
            pressed={detailsOpen}
            onPressedChange={toggleBotDetails}
            aria-label="Toggle details"
            variant="ghost"
            size="sm"
          >
            <PanelRightIcon className="size-4" />
          </Toggle>
        </LabeledTooltipTrigger>
      </div>
    </header>
  );
}
