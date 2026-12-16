import { PanelRightIcon, XIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import { useIsMobile } from "~/lib/use-is-mobile";
import { toggleBotDetails, useBotDetailsStore } from "~/state/bot-details-store";

export function DetailsToggle() {
  const open = useBotDetailsStore((state) => state.open);
  const isMobile = useIsMobile();
  const closesFullScreenPanel = open && isMobile;

  return (
    <LabeledTooltipTrigger
      render={<span className="flex shrink-0" />}
      label={closesFullScreenPanel ? "Close details" : "Details"}
      side="bottom"
    >
      <Toggle
        className="shrink-0 [-webkit-app-region:no-drag]"
        pressed={open}
        onPressedChange={toggleBotDetails}
        aria-label={closesFullScreenPanel ? "Close details" : "Toggle details"}
        variant="ghost"
        size="sm"
      >
        {closesFullScreenPanel ? (
          <XIcon className="size-4" />
        ) : (
          <PanelRightIcon className="size-4" />
        )}
      </Toggle>
    </LabeledTooltipTrigger>
  );
}
