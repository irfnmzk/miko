import { Dialog } from "@base-ui/react/dialog";

import type { Task } from "~/api/types";
import { DialogFooter } from "~/components/ui/dialog-footer";
import { DialogHeader } from "~/components/ui/dialog-header";
import { DialogPanel } from "~/components/ui/dialog-panel";
import { DialogPopup } from "~/components/ui/dialog-popup";
import { DialogTitle } from "~/components/ui/dialog-title";
import { ListPager } from "~/features/lists/list-pager";
import { ListSearchField } from "~/features/lists/list-search-field";
import { TaskFilterToggle } from "~/features/tasks/task-filter-toggle";
import { TaskListRow } from "~/features/tasks/task-list-row";
import { useTaskList } from "~/features/tasks/use-task-list";

export function AllTasksDialog({
  open,
  onOpenChange,
  tasks,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  tasks: readonly Task[];
}) {
  const list = useTaskList(tasks);

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <DialogPopup className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{`Tasks · ${tasks.length}`}</DialogTitle>
          <ListSearchField query={list.query} onQueryChange={list.search} label="Search tasks" />
          <TaskFilterToggle value={list.filter} onChange={list.changeFilter} />
        </DialogHeader>
        <DialogPanel className="h-[min(60vh,40rem)]">
          {list.matchingCount === 0 ? (
            <p className="py-6 text-center text-sm text-muted-foreground">No tasks match.</p>
          ) : (
            <ul className="-mx-2 flex flex-col">
              {list.shown.map((task) => (
                <TaskListRow key={task.id} task={task} />
              ))}
            </ul>
          )}
        </DialogPanel>
        <DialogFooter className="block">
          <ListPager
            range={list.range}
            hasPrevious={list.hasPrevious}
            hasNext={list.hasNext}
            onPrevious={list.previous}
            onNext={list.next}
          />
        </DialogFooter>
      </DialogPopup>
    </Dialog.Root>
  );
}
