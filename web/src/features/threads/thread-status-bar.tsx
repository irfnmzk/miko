import type { Thread } from "~/api/types";
import { ThreadReady } from "~/api/types";
import { cardButtonClassName } from "~/features/cards/card-button-classes";
import { isActiveThread } from "~/features/threads/thread-status";
import { useThreadActions } from "~/features/threads/use-thread-actions";

export function ThreadStatusBar({ thread }: { thread: Thread }) {
  const actions = useThreadActions(thread);
  const ready = thread.state === ThreadReady && !thread.running;
  if (!ready && isActiveThread(thread)) return null;

  return (
    <div className="mb-2 flex min-h-10 items-center justify-between gap-3 rounded-2xl bg-(--bot-message-surface) py-1 pr-1 pl-3.5 dark:border dark:border-border/50">
      <span className="min-w-0 truncate text-sm text-muted-foreground">
        {ready ? "Ready" : "Finished · reply to reopen"}
      </span>
      {actions.error ? (
        <span role="alert" className="min-w-0 truncate text-xs text-destructive-foreground">
          {actions.error}
        </span>
      ) : null}
      {ready ? (
        <button
          type="button"
          disabled={actions.finishing}
          onClick={() => void actions.finish()}
          className={cardButtonClassName(true)}
        >
          Finish
        </button>
      ) : null}
    </div>
  );
}
