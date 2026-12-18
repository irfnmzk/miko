import type { Bot, Task } from "~/api/types";
import { ThreadMenu } from "~/features/threads/thread-menu";
import { ThreadPaneSubtitle } from "~/features/threads/thread-pane-subtitle";
import { cn } from "~/lib/utils";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";

export function ThreadChatHeader({ bot, task }: { bot: Bot; task: Task }) {
  return (
    <header
      data-chat-header
      className={cn(
        "flex shrink-0 flex-col bg-background pt-[var(--workspace-controls-top)] pr-[calc(var(--workspace-gutter-end)+var(--window-controls-width))] pb-2 pl-(--workspace-gutter-start)",
        collapsedSidebarTitlebarInsetClassName,
      )}
    >
      <div className="flex h-[var(--workspace-topbar-height)] min-w-0 items-center">
        <ThreadMenu bot={bot} task={task} />
      </div>
      <ThreadPaneSubtitle
        task={task}
        className="-mt-1 ps-1.5 max-md:ms-[calc(var(--workspace-controls-left)_+_(var(--workspace-titlebar-control-size)_-_1.25rem)_/_2_-_var(--workspace-titlebar-content-left))] max-md:ps-0"
      />
    </header>
  );
}
