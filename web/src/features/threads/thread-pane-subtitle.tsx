import type { Bot, Task } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { TaskGroupLabel } from "~/features/groups/task-group-label";
import { TaskStateDot } from "~/features/tasks/task-state-dot";
import { taskStateLabel } from "~/features/tasks/task-state";

export function ThreadPaneSubtitle({ bot, task }: { bot: Bot; task: Task }) {
  return (
    <p className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
      <TaskStateDot task={task} labelled={false} />
      <span className="shrink-0 text-foreground">{taskStateLabel(task)}</span>
      <span aria-hidden>·</span>
      <span className="flex min-w-0 items-center gap-1">
        <BotAvatar bot={bot} className="size-4 shrink-0" />
        <span className="min-w-0 truncate">{bot.name}</span>
      </span>
      <TaskGroupLabel task={task} />
    </p>
  );
}
