import { FileDiffIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { Toggle } from "~/components/ui/toggle";
import { diffToggleShortcutLabel, platformIsMac } from "~/features/diff/diff-toggle-shortcut";
import { toggleDiffPanel, useDiffPanelStore } from "~/state/diff-panel-store";

export function DiffToggleButton({ sessionId }: { sessionId: string }) {
  const open = useDiffPanelStore((state) => state.openBySession[sessionId] ?? false);
  const shortcut = diffToggleShortcutLabel(platformIsMac(navigator.platform));
  return (
    <div
      className="absolute top-[var(--workspace-controls-top)] right-[calc(env(safe-area-inset-right)+0.75rem)] z-50 flex h-[var(--workspace-topbar-height)] items-center [-webkit-app-region:no-drag]"
      data-workspace-titlebar-controls
    >
      <div className="flex h-full shrink-0 items-center gap-1 [-webkit-app-region:no-drag]">
        <LabeledTooltipTrigger
          render={<span className="flex shrink-0" />}
          label={`Toggle diff panel (${shortcut})`}
          side="bottom"
        >
          <Toggle
            className="shrink-0 [-webkit-app-region:no-drag]"
            pressed={open}
            onPressedChange={() => toggleDiffPanel(sessionId)}
            aria-label="Toggle diff panel"
            data-diff-panel-toggle
            variant="ghost"
            size="sm"
          >
            <FileDiffIcon className="size-4" />
          </Toggle>
        </LabeledTooltipTrigger>
      </div>
    </div>
  );
}
