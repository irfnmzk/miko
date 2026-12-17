import type { Bot, Task, TaskThread } from "~/api/types";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { ThreadChatColumn } from "~/features/threads/thread-chat-column";
import { ThreadChatHeader } from "~/features/threads/thread-chat-header";

export function ThreadChat({ bot, task, thread }: { bot: Bot; task: Task; thread: TaskThread }) {
  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <ThreadChatColumn
          bot={bot}
          task={task}
          thread={thread}
          header={<ThreadChatHeader bot={bot} task={task} />}
        />
      </div>
    </SidebarInset>
  );
}
