import { TerminalSquare } from "lucide-react";

import { PanelTabCloseButton } from "~/components/ui/panel-tab-close-button";
import { cn } from "~/lib/utils";

export function TerminalTabRow({
  label,
  active,
  onSelect,
  onClose,
}: {
  label: string;
  active: boolean;
  onSelect: () => void;
  onClose: () => void;
}) {
  return (
    <div
      onClick={(event) => {
        if (event.target === event.currentTarget) onSelect();
      }}
      className={cn(
        "group/tab flex h-6 w-full cursor-pointer items-center gap-0.5 rounded-md pl-1.5 text-xs",
        active
          ? "bg-accent text-foreground"
          : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
      )}
      data-terminal-tab
    >
      <PanelTabCloseButton label={`Close ${label}`} onClick={onClose} tooltip={`Close ${label}`}>
        <TerminalSquare className="size-3 shrink-0" />
      </PanelTabCloseButton>
      <button
        type="button"
        className="flex min-w-0 flex-1 cursor-pointer items-center gap-1 self-stretch pr-2 text-left"
        onClick={onSelect}
      >
        <span className="truncate">{label}</span>
      </button>
    </div>
  );
}
