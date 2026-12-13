import { Plus, Trash2 } from "lucide-react";

import { TerminalActionButton } from "~/features/terminal/terminal-action-button";

export function TerminalFloatingActions({
  onNewTerminal,
  onCloseTerminal,
}: {
  onNewTerminal: () => void;
  onCloseTerminal: () => void;
}) {
  return (
    <div className="pointer-events-none absolute right-2 top-2 z-20">
      <div className="pointer-events-auto inline-flex items-center overflow-hidden rounded-md border border-border/80 bg-background shadow-xs">
        <TerminalActionButton
          className="p-1 text-foreground/90 transition-colors hover:bg-accent"
          onClick={onNewTerminal}
          label="New Terminal"
        >
          <Plus className="size-3.25" />
        </TerminalActionButton>
        <div className="h-4 w-px bg-border/80" />
        <TerminalActionButton
          className="p-1 text-foreground/90 transition-colors hover:bg-accent"
          onClick={onCloseTerminal}
          label="Close Terminal"
        >
          <Trash2 className="size-3.25" />
        </TerminalActionButton>
      </div>
    </div>
  );
}
