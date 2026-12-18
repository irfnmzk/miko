import { Menu } from "@base-ui/react/menu";
import { CheckIcon, EllipsisIcon, RotateCcwIcon, UserRoundIcon } from "lucide-react";

import type { Bot, Task } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { isSettledTask } from "~/features/tasks/task-state";
import { useGiveTask } from "~/features/tasks/use-give-task";
import { useTaskActions } from "~/features/tasks/use-task-actions";

export function GroupTaskRowMenu({ task, members }: { task: Task; members: readonly Bot[] }) {
  const actions = useTaskActions(task);
  const giving = useGiveTask(task);
  const canGive = task.botId === "" && !isSettledTask(task);

  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${task.title}`}
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        {canGive
          ? members.map((member) => (
              <MenuItem
                key={member.id}
                disabled={giving.busy}
                onClick={() => void giving.give(member.id)}
              >
                <UserRoundIcon />
                Give to {member.name}
              </MenuItem>
            ))
          : null}
        {isSettledTask(task) ? (
          <MenuItem disabled={actions.busy} onClick={() => void actions.reopen()}>
            <RotateCcwIcon />
            Reopen task
          </MenuItem>
        ) : (
          <MenuItem disabled={actions.busy} onClick={() => void actions.finish()}>
            <CheckIcon />
            Mark as finished
          </MenuItem>
        )}
      </MenuPopup>
    </Menu.Root>
  );
}
