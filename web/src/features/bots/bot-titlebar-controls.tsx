import { PanelRightIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import { toggleBotDetails, useBotDetailsStore } from "~/state/bot-details-store";

export function BotTitlebarControls() {
  const open = useBotDetailsStore((state) => state.open);

  return (
    <div
      className="absolute top-[var(--workspace-controls-top)] right-[calc(env(safe-area-inset-right)+0.75rem+var(--window-controls-width))] z-[52] flex h-[var(--workspace-topbar-height)] items-center gap-1"
      data-workspace-titlebar-controls
    >
      <LabeledTooltipTrigger
        render={<span className="flex shrink-0" />}
        label="Details"
        side="bottom"
      >
        <Toggle
          className="shrink-0"
          pressed={open}
          onPressedChange={toggleBotDetails}
          aria-label="Toggle details"
          variant="ghost"
          size="sm"
        >
          <PanelRightIcon className="size-4" />
        </Toggle>
      </LabeledTooltipTrigger>
    </div>
  );
}
