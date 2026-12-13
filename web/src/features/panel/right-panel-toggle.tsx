import type { ReactNode } from "react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import {
  rightPanelTab,
  toggleRightPanelTab,
  useRightPanelStore,
  type RightPanelTab,
} from "~/state/right-panel-store";

export function RightPanelToggle({
  sessionId,
  tab,
  label,
  tooltip,
  children,
}: {
  sessionId: string;
  tab: RightPanelTab;
  label: string;
  tooltip: string;
  children: ReactNode;
}) {
  const pressed = useRightPanelStore(
    (state) => state.openBySession[sessionId] === true && rightPanelTab(state, sessionId) === tab,
  );
  return (
    <LabeledTooltipTrigger
      render={<span className="flex shrink-0" />}
      label={tooltip}
      side="bottom"
    >
      <Toggle
        className="shrink-0 [-webkit-app-region:no-drag]"
        pressed={pressed}
        onPressedChange={() => toggleRightPanelTab(sessionId, tab)}
        aria-label={label}
        data-right-panel-toggle={tab}
        variant="ghost"
        size="sm"
      >
        {children}
      </Toggle>
    </LabeledTooltipTrigger>
  );
}
