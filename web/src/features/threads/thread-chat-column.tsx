import type { CSSProperties, ReactNode } from "react";

import type { Bot, Task, TaskThread } from "~/api/types";
import { ChatCanvas } from "~/features/chat/chat-canvas";
import { ChatComposer } from "~/features/chat/chat-composer";
import { useElementHeight } from "~/features/chat/use-element-height";
import { threadLeading } from "~/features/threads/thread-leading";
import { ThreadStatusBar } from "~/features/threads/thread-status-bar";
import { useThreadChat } from "~/features/threads/use-thread-chat";
import { useBotActivityStore } from "~/state/bot-activity-store";
import { useMarkTaskSeen } from "~/features/threads/use-mark-task-seen";

const chatColumnStyle: CSSProperties = {
  "--chat-header-height": "var(--workspace-topbar-height)",
};

export function ThreadChatColumn({
  bot,
  task,
  thread,
  header,
  inPane = false,
}: {
  bot: Bot;
  task: Task;
  thread: TaskThread;
  header: ReactNode;
  inPane?: boolean;
}) {
  const chat = useThreadChat(task, thread);
  const composerOverlay = useElementHeight();
  const showActivity = useBotActivityStore((state) => state.show);
  useMarkTaskSeen(thread, chat.items);

  return (
    <div
      className="flex min-h-0 min-w-0 flex-1 flex-col overflow-clip"
      data-chat-column
      style={chatColumnStyle}
    >
      {header}
      <ChatCanvas
        sessionId={thread.sessionId}
        session={chat.session}
        items={chat.items}
        itemsLoaded={chat.itemsLoaded}
        error={chat.error}
        composerOverlay={composerOverlay}
        showActivity={showActivity}
        leading={threadLeading(task, chat.items, inPane)}
        composer={
          <>
            <ThreadStatusBar task={task} running={chat.session.running} onlyReady={inPane} />
            <ChatComposer
              key={thread.sessionId}
              sessionId={thread.sessionId}
              session={chat.session}
              items={chat.items}
              bot={bot}
            />
          </>
        }
      />
    </div>
  );
}
