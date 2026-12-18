import type { Task } from "~/api/types";
import { TaskReview } from "~/api/types";
import { cardButtonClassName } from "~/features/cards/card-button-classes";
import { isSettledTask, isWaitingOnYou, waitingLabel } from "~/features/tasks/task-state";
import { useTaskActions } from "~/features/tasks/use-task-actions";

export function ThreadStatusBar({
  task,
  running,
  onlyReady = false,
}: {
  task: Task;
  running: boolean;
  onlyReady?: boolean;
}) {
  const actions = useTaskActions(task);
  const waiting = isWaitingOnYou(task, running);
  if (onlyReady && !(waiting && task.state === TaskReview)) return null;
  if (!waiting && !isSettledTask(task)) return null;

  return (
    <div className="mb-2 flex min-h-10 items-center justify-between gap-3 rounded-2xl bg-(--bot-message-surface) py-1 pr-1 pl-3.5 dark:border dark:border-border/50">
      <span className="min-w-0 truncate text-sm text-muted-foreground">
        {waiting ? waitingLabel(task) : "Done · reply to reopen"}
      </span>
      {actions.error ? (
        <span role="alert" className="min-w-0 truncate text-xs text-destructive-foreground">
          {actions.error}
        </span>
      ) : null}
      {waiting ? (
        <button
          type="button"
          disabled={actions.busy}
          onClick={() => void actions.finish()}
          className={cardButtonClassName(true)}
        >
          Mark as done
        </button>
      ) : null}
    </div>
  );
}
