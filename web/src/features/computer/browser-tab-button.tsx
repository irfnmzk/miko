import { XIcon } from "lucide-react";

import type { BrowserTab } from "~/api/types";
import { cn } from "~/lib/utils";

export function BrowserTabButton({
  tab,
  onSelect,
  onClose,
}: {
  tab: BrowserTab;
  onSelect: () => void;
  onClose: () => void;
}) {
  const title = tab.title || tab.url || "New tab";

  return (
    <div
      className={cn(
        "group flex h-7 max-w-48 min-w-24 shrink items-center gap-1 rounded-md border pr-1 pl-2.5",
        tab.active
          ? "border-border bg-background text-foreground shadow-xs/5"
          : "border-transparent text-muted-foreground hover:bg-accent hover:text-foreground",
      )}
    >
      <button
        type="button"
        title={tab.url}
        aria-pressed={tab.active}
        onClick={onSelect}
        className="min-w-0 flex-1 cursor-pointer truncate text-left text-xs outline-none"
      >
        {title}
      </button>
      <button
        type="button"
        aria-label={`Close ${title}`}
        onClick={onClose}
        className="flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-sm text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      >
        <XIcon className="size-3" />
      </button>
    </div>
  );
}
