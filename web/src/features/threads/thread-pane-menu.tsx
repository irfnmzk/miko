import { Menu } from "@base-ui/react/menu";
import { useNavigate } from "@tanstack/react-router";
import { CheckIcon, EllipsisIcon, Maximize2Icon, RotateCcwIcon, SquareIcon } from "lucide-react";

import type { Bot, Task } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { isSettledTask } from "~/features/tasks/task-state";
import { useTaskActions } from "~/features/tasks/use-task-actions";
import { useThreadRunning } from "~/features/threads/use-thread-running";

export function ThreadPaneMenu({ bot, task }: { bot: Bot; task: Task }) {
  const actions = useTaskActions(task);
  const running = useThreadRunning(task);
  const navigate = useNavigate();
  const threadId = task.thread?.id ?? "";

  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label="Thread menu"
        className="flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring data-popup-open:bg-accent sm:size-7 [-webkit-app-region:no-drag]"
      >
        <EllipsisIcon className="size-4" />
      </Menu.Trigger>
      <MenuPopup align="end">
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
        {running ? (
          <MenuItem disabled={actions.busy} onClick={() => void actions.stop()}>
            <SquareIcon />
            Stop
          </MenuItem>
        ) : null}
        <MenuItem
          onClick={() =>
            void navigate({
              to: "/bots/$botId/threads/$threadId",
              params: { botId: bot.id, threadId },
              search: { from: "main", full: true },
            })
          }
        >
          <Maximize2Icon />
          Open full page
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
