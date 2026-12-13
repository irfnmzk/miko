import { Plus, Trash2 } from "lucide-react";

import type { Terminal } from "~/api/types";
import { TerminalActionButton } from "~/features/terminal/terminal-action-button";
import { terminalLabel } from "~/features/terminal/terminal-label";
import { TerminalTabRow } from "~/features/terminal/terminal-tab-row";

export function TerminalSidebar({
  terminals,
  activeId,
  onSelect,
  onNewTerminal,
  onClose,
}: {
  terminals: readonly Terminal[];
  activeId: string;
  onSelect: (terminal: Terminal) => void;
  onNewTerminal: () => void;
  onClose: (terminal: Terminal) => void;
}) {
  const activeTerminal = terminals.find((terminal) => terminal.id === activeId);
  return (
    <aside className="flex w-36 min-w-36 flex-col border border-border/70 bg-muted/10">
      <div className="flex h-[22px] items-stretch justify-end border-b border-border/70">
        <div className="inline-flex h-full items-stretch any-pointer-coarse:relative any-pointer-coarse:z-30">
          <TerminalActionButton
            className="inline-flex h-full items-center px-1 text-foreground/90 transition-colors hover:bg-accent/70"
            onClick={onNewTerminal}
            label="New Terminal"
          >
            <Plus className="size-3.25" />
          </TerminalActionButton>
          <TerminalActionButton
            className="inline-flex h-full items-center border-l border-border/70 px-1 text-foreground/90 transition-colors hover:bg-accent/70"
            onClick={() => {
              if (activeTerminal) onClose(activeTerminal);
            }}
            label="Close Terminal"
          >
            <Trash2 className="size-3.25" />
          </TerminalActionButton>
        </div>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-1 py-1">
        <div className="flex flex-col gap-0.5">
          {terminals.map((terminal, index) => (
            <TerminalTabRow
              key={terminal.id}
              label={terminalLabel(index)}
              active={terminal.id === activeId}
              onSelect={() => onSelect(terminal)}
              onClose={() => onClose(terminal)}
            />
          ))}
        </div>
      </div>
    </aside>
  );
}
