import type { Bot } from "~/api/types";
import { SidePane } from "~/features/threads/side-pane";
import { ThreadChatColumn } from "~/features/threads/thread-chat-column";
import { ThreadPaneHeader } from "~/features/threads/thread-pane-header";
import { ThreadPaneMissing } from "~/features/threads/thread-pane-missing";
import { useCloseThreadPane } from "~/features/threads/use-close-thread-pane";
import { useThreadTask } from "~/features/threads/use-thread-task";

export function ThreadPane({ bot, threadId }: { bot: Bot; threadId: string }) {
  const found = useThreadTask(bot.id, threadId);
  const close = useCloseThreadPane(bot.id);

  return (
    <SidePane label="Thread">
      {found.task !== null && found.thread !== null ? (
        <ThreadChatColumn
          key={found.thread.sessionId}
          bot={bot}
          task={found.task}
          thread={found.thread}
          inPane
          header={<ThreadPaneHeader bot={bot} task={found.task} onClose={close} />}
        />
      ) : (
        <ThreadPaneMissing loading={!found.loaded} onClose={close} />
      )}
    </SidePane>
  );
}
