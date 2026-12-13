import { DiffToggleButton } from "~/features/diff/diff-toggle-button";
import { FilesToggleButton } from "~/features/files/files-toggle-button";
import { TerminalToggleButton } from "~/features/terminal/terminal-toggle-button";

export function PanelToggleControls({ sessionId }: { sessionId: string }) {
  return (
    <div
      className="absolute top-[var(--workspace-controls-top)] right-[calc(env(safe-area-inset-right)+0.75rem)] z-50 flex h-[var(--workspace-topbar-height)] items-center [-webkit-app-region:no-drag]"
      data-workspace-titlebar-controls
    >
      <div className="flex h-full shrink-0 items-center gap-1 [-webkit-app-region:no-drag]">
        <TerminalToggleButton sessionId={sessionId} />
        <FilesToggleButton sessionId={sessionId} />
        <DiffToggleButton sessionId={sessionId} />
      </div>
    </div>
  );
}
