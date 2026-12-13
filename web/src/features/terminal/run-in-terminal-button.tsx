import { PlayIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { reportTerminalFailure, runInTerminal } from "~/features/terminal/terminal-actions";

export function RunInTerminalButton({
  sessionId,
  command,
}: {
  sessionId: string;
  command: string;
}) {
  return (
    <LabeledTooltipTrigger
      label="Run in terminal"
      render={
        <Button
          type="button"
          variant="ghost-muted"
          size="icon-xs"
          className="shrink-0"
          onClick={(event) => {
            event.stopPropagation();
            reportTerminalFailure(runInTerminal(sessionId, command));
          }}
          aria-label="Run in terminal"
          data-run-in-terminal
        />
      }
    >
      <PlayIcon className="size-3" />
    </LabeledTooltipTrigger>
  );
}
