import { XIcon } from "lucide-react";

import type { WaitingItem } from "~/api/types";
import { Button } from "~/components/ui/button";

export function NeedsYouRow({
  item,
  showGroup,
  onOpen,
  onDismiss,
}: {
  item: WaitingItem;
  showGroup: boolean;
  onOpen: () => void;
  onDismiss: () => void;
}) {
  return (
    <li className="flex min-w-0 items-center gap-1 rounded-md py-1 pr-1 pl-2 hover:bg-accent">
      <button
        type="button"
        className="flex min-w-0 flex-1 items-baseline gap-2 text-left"
        title={item.text}
        onClick={onOpen}
      >
        <span className="min-w-0 truncate text-sm text-foreground">{item.text}</span>
        {showGroup && item.groupName !== "" ? (
          <span className="shrink-0 text-xs text-muted-foreground">{item.groupName}</span>
        ) : null}
        {item.taskTitle !== "" ? (
          <span className="max-w-[40%] shrink-0 truncate text-xs text-muted-foreground">
            {item.taskTitle}
          </span>
        ) : null}
      </button>
      <Button
        size="icon-xs"
        variant="ghost-muted"
        aria-label={`Dismiss ${item.text}`}
        onClick={onDismiss}
      >
        <XIcon />
      </Button>
    </li>
  );
}
