import type { Bot, Task, TaskThread } from "~/api/types";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { ThreadChatColumn } from "~/features/threads/thread-chat-column";
import { ThreadChatHeader } from "~/features/threads/thread-chat-header";
import { chatViewportClassName } from "~/features/chat/chat-viewport";

export function ThreadChat({ bot, task, thread }: { bot: Bot; task: Task; thread: TaskThread }) {
  return (
    <SidebarInset className={chatViewportClassName}>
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
