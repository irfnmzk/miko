import type { CSSProperties } from "react";

import type { Bot, Thread } from "~/api/types";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { ChatCanvas } from "~/features/chat/chat-canvas";
import { ChatComposer } from "~/features/chat/chat-composer";
import { useElementHeight } from "~/features/chat/use-element-height";
import { ThreadChatHeader } from "~/features/threads/thread-chat-header";
import { ThreadStatusBar } from "~/features/threads/thread-status-bar";
import { useThreadChat } from "~/features/threads/use-thread-chat";
import { useBotActivityStore } from "~/state/bot-activity-store";

const chatColumnStyle: CSSProperties = {
  "--chat-header-height": "var(--workspace-topbar-height)",
};

export function ThreadChat({ bot, thread }: { bot: Bot; thread: Thread }) {
  const chat = useThreadChat(thread);
  const composerOverlay = useElementHeight();
  const showActivity = useBotActivityStore((state) => state.show);

  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <div
          className="flex min-h-0 min-w-0 flex-1 flex-col overflow-clip"
          data-chat-column
          style={chatColumnStyle}
        >
          <ThreadChatHeader bot={bot} thread={thread} />
          <ChatCanvas
            sessionId={thread.sessionId}
            session={chat.session}
            items={chat.items}
            itemsLoaded={chat.itemsLoaded}
            error={chat.error}
            composerOverlay={composerOverlay}
            showActivity={showActivity}
            composer={
              <>
                <ThreadStatusBar thread={thread} />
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
      </div>
    </SidebarInset>
  );
}
