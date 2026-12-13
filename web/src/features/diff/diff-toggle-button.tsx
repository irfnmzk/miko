import { FileDiffIcon } from "lucide-react";

import { diffToggleShortcutLabel } from "~/features/diff/diff-toggle-shortcut";
import { RightPanelToggle } from "~/features/panel/right-panel-toggle";
import { platformIsMac } from "~/lib/mod-shortcut";

export function DiffToggleButton({ sessionId }: { sessionId: string }) {
  const shortcut = diffToggleShortcutLabel(platformIsMac(navigator.platform));
  return (
    <RightPanelToggle
      sessionId={sessionId}
      tab="diff"
      label="Toggle diff panel"
      tooltip={`Toggle diff panel (${shortcut})`}
    >
      <FileDiffIcon className="size-4" />
    </RightPanelToggle>
  );
}
