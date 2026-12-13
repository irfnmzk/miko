import { PanelBottomIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import { reportTerminalFailure, toggleTerminalDrawer } from "~/features/terminal/terminal-actions";
import { terminalToggleShortcutLabel } from "~/features/terminal/terminal-shortcuts";
import { platformIsMac } from "~/lib/mod-shortcut";
import { useTerminalStore } from "~/state/terminal-store";

export function TerminalToggleButton({ sessionId }: { sessionId: string }) {
  const open = useTerminalStore((state) => state.openBySession[sessionId] === true);
  const shortcut = terminalToggleShortcutLabel(platformIsMac(navigator.platform));
  return (
    <LabeledTooltipTrigger
      render={<span className="flex shrink-0" />}
      label={`Toggle terminal drawer (${shortcut})`}
      side="bottom"
    >
      <Toggle
        className="shrink-0 [-webkit-app-region:no-drag]"
        pressed={open}
        onPressedChange={() => reportTerminalFailure(toggleTerminalDrawer(sessionId))}
        aria-label="Toggle terminal drawer"
        data-terminal-toggle
        variant="ghost"
        size="sm"
      >
        <PanelBottomIcon className="size-4" />
      </Toggle>
    </LabeledTooltipTrigger>
  );
}
