import type { Bot, Task } from "~/api/types";
import { TaskBranchList } from "~/features/tasks/task-branch-list";
import { ThreadMenu } from "~/features/threads/thread-menu";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

export function ThreadChatHeader({ bot, task }: { bot: Bot; task: Task }) {
  return (
    <header
      data-chat-header
      className={cn(
        "relative flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center bg-background pl-(--workspace-gutter-start) pr-(--workspace-gutter-end)",
        collapsedSidebarTitlebarInsetClassName,
      )}
    >
      <div className="pointer-events-none absolute inset-x-0 inset-y-0 flex items-center justify-center pt-3 px-[calc(7rem+var(--window-controls-width))]">
        <ThreadMenu bot={bot} task={task} />
      </div>
      <TaskBranchList
        task={task}
        className="ms-auto max-w-[min(18rem,30%)] items-end pt-3 max-md:hidden"
      />
    </header>
  );
}
