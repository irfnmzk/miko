import { Menu } from "@base-ui/react/menu";
import {
  CheckIcon,
  EllipsisIcon,
  MessagesSquareIcon,
  RotateCcwIcon,
  SquareIcon,
} from "lucide-react";

import type { Task } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { isSettledTask, opensThreadOnClick } from "~/features/tasks/task-state";
import { useOpenTaskDraft } from "~/features/tasks/use-open-task-draft";
import { useTaskActions } from "~/features/tasks/use-task-actions";
import { useOpenThread } from "~/features/threads/use-open-thread";
import { useThreadRunning } from "~/features/threads/use-thread-running";

export function TaskRowMenu({ task }: { task: Task }) {
  const actions = useTaskActions(task);
  const openThread = useOpenThread();
  const openDraft = useOpenTaskDraft();
  const running = useThreadRunning(task);
  const thread = task.thread;

  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${task.title}`}
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="end">
        {thread === undefined ? null : (
          <MenuItem onClick={() => openThread(task.botId, thread.id)}>
            <MessagesSquareIcon />
            Open thread
          </MenuItem>
        )}
        {opensThreadOnClick(task) ? (
          <MenuItem onClick={() => openDraft(task.botId, task.id)}>
            <MessagesSquareIcon />
            Open in a thread
          </MenuItem>
        ) : null}
        {thread !== undefined && running ? (
          <MenuItem disabled={actions.busy} onClick={() => void actions.stop()}>
            <SquareIcon />
            Stop
          </MenuItem>
        ) : null}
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
