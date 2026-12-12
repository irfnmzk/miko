import { ChevronDownIcon } from "lucide-react";

import { cn } from "~/lib/utils";

export function SidebarSectionHeader({
  label,
  count,
  expanded,
  onToggle,
  className,
}: {
  label: string;
  count: number;
  expanded: boolean;
  onToggle: () => void;
  className?: string;
}) {
  return (
    <li className={cn("relative mx-0.5 h-8 list-none", className)}>
      <button
        type="button"
        aria-expanded={expanded}
        onClick={onToggle}
        className="flex h-8 w-full cursor-pointer items-center gap-2 rounded-md px-2 text-left text-xs font-medium text-sidebar-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/70"
      >
        <span className="min-w-0 truncate">{label}</span>
        <span aria-hidden className="invisible h-px min-w-2 flex-1 bg-sidebar-border/50" />
        <span className="font-normal tabular-nums">{count}</span>
        <ChevronDownIcon
          aria-hidden
          className={cn("size-3 shrink-0 transition-transform", !expanded && "-rotate-90")}
        />
      </button>
    </li>
  );
}
