import { TerminalIcon } from "lucide-react";

import type { BackgroundCommand } from "~/api/types";
import { Spinner } from "~/components/ui/spinner";
import { commandRunningText, commandTitle } from "~/features/background/background-summary";

export function BackgroundCommandRow({
  command,
  now,
  stopping,
  onStop,
}: {
  command: BackgroundCommand;
  now: number;
  stopping: boolean;
  onStop: () => void;
}) {
  return (
    <li className="flex min-h-8 items-center gap-2 rounded-lg px-2 py-1">
      <TerminalIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
      <Spinner size="xs" tone="muted" className="shrink-0" />
      <span className="min-w-0 flex-1 truncate font-mono text-xs" title={command.line}>
        {commandTitle(command)}
      </span>
      <span className="shrink-0 text-secondary-label text-xs tabular-nums">
        {commandRunningText(command, now)}
      </span>
      <button
        type="button"
        className="shrink-0 cursor-pointer rounded-md px-2 py-0.5 font-medium text-xs hover:bg-accent disabled:cursor-default disabled:opacity-64"
        disabled={stopping}
        onClick={onStop}
      >
        {stopping ? "Stopping…" : "Stop"}
      </button>
    </li>
  );
}
