import { FilesIcon } from "lucide-react";

import { RightPanelToggle } from "~/features/panel/right-panel-toggle";

export function FilesToggleButton({ sessionId }: { sessionId: string }) {
  return (
    <RightPanelToggle
      sessionId={sessionId}
      tab="files"
      label="Toggle files panel"
      tooltip="Toggle files panel"
    >
      <FilesIcon className="size-4" />
    </RightPanelToggle>
  );
}
