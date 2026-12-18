import type { ThreadMention } from "~/api/types";
import { useTaskStatusFooter } from "~/features/chat/use-task-status-footer";
import { StatusSlime } from "~/features/tasks/status-slime";
import { ThreadLink } from "~/features/threads/thread-link";
import { cn } from "~/lib/utils";

export function TaskStatusFooter({ thread }: { thread: ThreadMention }) {
  const footer = useTaskStatusFooter(thread);
  if (footer === null) return null;

  return (
    <div className="-mt-1 flex min-w-0 max-w-[85%] items-start gap-1.5 ps-4 text-xs">
      <span
        aria-hidden
        className="h-3 w-2.5 shrink-0 rounded-bl-md border-b border-l border-muted-foreground/40"
      />
      <ThreadLink
        botId={thread.botId}
        threadId={thread.id}
        fromMain
        className="inline-flex min-w-0 items-center gap-1.5 rounded-sm pt-1 text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      >
        <StatusSlime look={footer.look} className="h-3.5 w-[1.17rem]" />
        <span className={cn("shrink-0", footer.stateClassName)}>{footer.label}</span>
        {footer.detail === "" ? null : (
          <span className="min-w-0 truncate" dir="auto">
            · {footer.detail}
          </span>
        )}
      </ThreadLink>
    </div>
  );
}
