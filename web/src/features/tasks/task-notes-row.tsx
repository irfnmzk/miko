import { Popover as PopoverPrimitive } from "@base-ui/react/popover";

import type { Task } from "~/api/types";
import { PopoverPopup } from "~/components/ui/popover-popup";
import { TaskRowContent } from "~/features/tasks/task-row-content";
import { taskCardOpenClassName, taskRowClassName } from "~/features/tasks/task-row-classes";

export function TaskNotesRow({
  task,
  taker = "",
  wholeCard = false,
}: {
  task: Task;
  taker?: string;
  wholeCard?: boolean;
}) {
  return (
    <PopoverPrimitive.Root>
      <PopoverPrimitive.Trigger
        render={
          <button type="button" className={wholeCard ? taskCardOpenClassName : taskRowClassName} />
        }
      >
        <TaskRowContent task={task} taker={taker} />
      </PopoverPrimitive.Trigger>
      <PopoverPopup side="bottom" align="start" padding="compact" className="w-72">
        <div className="flex flex-col gap-1.5 px-1">
          <p className="text-subheading text-foreground" dir="auto">
            {task.title}
          </p>
          <p
            className={
              task.notes.trim() === ""
                ? "text-sm text-muted-foreground"
                : "text-sm whitespace-pre-wrap text-foreground [overflow-wrap:anywhere]"
            }
            dir="auto"
          >
            {task.notes.trim() === "" ? "No notes." : task.notes}
          </p>
        </div>
      </PopoverPopup>
    </PopoverPrimitive.Root>
  );
}
