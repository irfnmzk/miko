import { MessagesSquareIcon } from "lucide-react";

import type { Task } from "~/api/types";
import { Button } from "~/components/ui/button";
import { TaskBranchList } from "~/features/tasks/task-branch-list";
import { opensThreadOnClick } from "~/features/tasks/task-state";
import { useOpenTaskDraft } from "~/features/tasks/use-open-task-draft";
import { useOpenThread } from "~/features/threads/use-open-thread";

export function TaskListRowDetails({ task }: { task: Task }) {
  const openThread = useOpenThread();
  const openDraft = useOpenTaskDraft();
  const notes = task.notes.trim();
  const thread = task.thread;

  return (
    <div className="flex flex-col items-start gap-2 pt-1 pr-2 pb-3 pl-7.5">
      <p
        dir="auto"
        className={
          notes === ""
            ? "text-sm text-muted-foreground"
            : "text-sm whitespace-pre-wrap text-foreground [overflow-wrap:anywhere]"
        }
      >
        {notes === "" ? "No notes." : notes}
      </p>
      <TaskBranchList task={task} />
      {thread !== undefined ? (
        <Button size="compact" variant="outline" onClick={() => openThread(task.botId, thread.id)}>
          <MessagesSquareIcon />
          Open thread
        </Button>
      ) : null}
      {opensThreadOnClick(task) ? (
        <Button size="compact" variant="outline" onClick={() => openDraft(task.botId, task.id)}>
          <MessagesSquareIcon />
          Open in a thread
        </Button>
      ) : null}
    </div>
  );
}
