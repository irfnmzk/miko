import { ChevronDownIcon } from "lucide-react";
import { useState } from "react";

import { cn } from "~/lib/utils";

export function ThreadPaneNotes({ notes }: { notes: string }) {
  const [expanded, setExpanded] = useState(false);
  const text = notes.trim();
  if (text === "") return null;

  return (
    <button
      type="button"
      aria-expanded={expanded}
      onClick={() => setExpanded(!expanded)}
      className="-mx-1 mt-1 flex min-w-0 cursor-pointer items-start gap-1 rounded-md px-1 py-0.5 text-left text-sm text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span
        dir="auto"
        className={cn(
          "min-w-0 flex-1 [overflow-wrap:anywhere]",
          expanded ? "whitespace-pre-wrap" : "truncate",
        )}
      >
        {text}
      </span>
      <ChevronDownIcon
        aria-hidden
        className={cn("mt-0.5 size-4 shrink-0 transition-transform", expanded && "rotate-180")}
      />
    </button>
  );
}
