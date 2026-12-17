import { Menu } from "@base-ui/react/menu";
import { CheckIcon, ChevronDownIcon } from "lucide-react";

import type { Task } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { isSettledTask } from "~/features/tasks/task-state";
import { useTaskActions } from "~/features/tasks/use-task-actions";
import { ThreadTitle } from "~/features/threads/thread-title";

export function ThreadTitleMenu({ task, align }: { task: Task; align: "start" | "center" }) {
  const actions = useTaskActions(task);
  if (isSettledTask(task)) {
    return (
      <div className="min-w-0 px-1.5">
        <ThreadTitle title={task.title} />
      </div>
    );
  }

  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label={`${task.title} menu`}
        className="flex min-w-0 cursor-pointer items-center gap-1.5 rounded-lg py-1.5 pr-2 pl-1.5 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring data-popup-open:bg-accent"
      >
        <ThreadTitle title={task.title} />
        <ChevronDownIcon className="size-4 shrink-0 text-muted-foreground" />
      </Menu.Trigger>
      <MenuPopup align={align}>
        <MenuItem disabled={actions.busy} onClick={() => void actions.finish()}>
          <CheckIcon />
          Mark as finished
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
