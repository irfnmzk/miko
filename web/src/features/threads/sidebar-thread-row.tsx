import type { Task } from "~/api/types";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { TaskStateIcon } from "~/features/tasks/task-state-icon";
import { ThreadLink } from "~/features/threads/thread-link";

export function SidebarThreadRow({ task, isActive }: { task: Task; isActive: boolean }) {
  if (task.thread === undefined) return null;

  return (
    <li className="list-none">
      <ThreadLink
        inBotChat
        botId={task.botId}
        threadId={task.thread.id}
        isActive={isActive}
        className={sidebarRowSurfaceClassName(isActive, false)}
      >
        <span className="flex h-8 min-w-0 items-center gap-2 px-(--sidebar-row-content-inset)">
          <span className="flex w-6 shrink-0 items-center justify-center">
            <TaskStateIcon task={task} />
          </span>
          <span className="min-w-0 truncate text-sm text-sidebar-foreground" dir="auto">
            {task.title}
          </span>
        </span>
      </ThreadLink>
    </li>
  );
}
