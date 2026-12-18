import { MessagesSquareIcon } from "lucide-react";

import type { Item, ThreadMention } from "~/api/types";
import { useTaskLine } from "~/features/chat/use-task-line";
import { ThreadLink } from "~/features/threads/thread-link";
import { cn } from "~/lib/utils";

export function TaskLine({ item, thread }: { item: Item; thread: ThreadMention }) {
  const line = useTaskLine(item, thread);
  const botName = line.botName;

  return (
    <div className="flex min-w-0 items-center gap-1.5 ps-1 text-xs">
      <ThreadLink
        botId={thread.botId}
        threadId={thread.id}
        fromMain
        className="inline-flex min-w-0 items-center gap-1.5 rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      >
        <MessagesSquareIcon aria-hidden className="size-3.5 shrink-0" />
        <span className="min-w-0 truncate font-medium text-foreground" dir="auto">
          {line.title}
        </span>
        {botName === null ? null : <span className="shrink-0">· {botName}</span>}
        {line.state === null ? null : (
          <span className={cn("shrink-0", line.state.className)}>· {line.state.label}</span>
        )}
      </ThreadLink>
    </div>
  );
}
