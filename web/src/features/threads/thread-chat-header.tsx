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
        "flex min-h-[var(--workspace-topbar-height)] shrink-0 flex-col justify-center gap-0.5 bg-background pt-[var(--workspace-controls-top)] pr-[calc(var(--workspace-gutter-end)+var(--window-controls-width))] pb-2 pl-(--workspace-gutter-start)",
        collapsedSidebarTitlebarInsetClassName,
      )}
    >
      <ThreadMenu bot={bot} task={task} />
      <ThreadPaneSubtitle task={task} className="ps-1.5" />
    </header>
  );
}
