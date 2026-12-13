import type { ReactNode } from "react";

import { cn } from "~/lib/utils";

export function RightPanelTabButton({
  title,
  icon,
  active,
  pending,
  onSelect,
}: {
  title: string;
  icon: ReactNode;
  active: boolean;
  pending: boolean;
  onSelect: () => void;
}) {
  return (
    <button
      type="button"
      role="tab"
      aria-selected={active}
      data-active-tab={active}
      onClick={onSelect}
      className={cn(
        "cursor-pointer group/tab relative isolate flex h-6 max-w-36 shrink-0 items-center gap-1.5 rounded-md pr-2 pl-1.5 text-xs",
        active
          ? "bg-accent text-foreground"
          : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
      )}
    >
      <span className="relative flex size-4 shrink-0 items-center justify-center">
        {icon}
        {pending ? (
          <span
            className="absolute -right-0.5 -bottom-0.5 size-1.5 rounded-full bg-current"
            aria-hidden
          />
        ) : null}
      </span>
      <span className="truncate">{title}</span>
    </button>
  );
}
