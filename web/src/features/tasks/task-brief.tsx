import type { Task } from "~/api/types";
import { botBubbleClassName, botBubbleTextClassName } from "~/features/chat/bot-bubble-classes";

export function TaskBrief({ task, waiting }: { task: Task; waiting: boolean }) {
  const notes = task.notes.trim();

  return (
    <div className="flex min-w-0 flex-col items-start gap-1.5">
      <div className={botBubbleClassName} data-task-brief="">
        <div className={botBubbleTextClassName} dir="auto">
          <p className="font-medium">{task.title}</p>
          {notes === "" ? null : <p className="mt-1 whitespace-pre-wrap">{notes}</p>}
        </div>
      </div>
      {waiting ? (
        <p className="px-1 text-xs text-muted-foreground">
          Send a message to start working on this task here.
        </p>
      ) : null}
    </div>
  );
}
