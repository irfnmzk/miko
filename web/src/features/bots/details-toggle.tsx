import { PanelRightIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import { toggleBotDetails, useBotDetailsStore } from "~/state/bot-details-store";

export function DetailsToggle() {
  const open = useBotDetailsStore((state) => state.open);

  return (
    <LabeledTooltipTrigger
      render={<span className="flex shrink-0" />}
      label="Details"
      side="bottom"
    >
      <Toggle
        className="shrink-0 [-webkit-app-region:no-drag]"
        pressed={open}
        onPressedChange={toggleBotDetails}
        aria-label="Toggle details"
        variant="ghost"
        size="sm"
      >
        <PanelRightIcon className="size-4" />
      </Toggle>
    </LabeledTooltipTrigger>
  );
}
