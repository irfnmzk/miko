import type { CSSProperties } from "react";

import type { Bot } from "~/api/types";
import { SidebarInset } from "~/components/ui/sidebar-inset";
import { BotChatHeader } from "~/features/bots/bot-chat-header";
import { BotDetailsPanel } from "~/features/bots/bot-details-panel";
import { BotTitlebarControls } from "~/features/bots/bot-titlebar-controls";
import { useBotChat } from "~/features/bots/use-bot-chat";
import { BotComputerOverlay } from "~/features/computer/bot-computer-overlay";
import { useCloseComputerOnLeave } from "~/features/computer/use-close-computer-on-leave";
import { ChatCanvas } from "~/features/chat/chat-canvas";
import { ChatComposer } from "~/features/chat/chat-composer";
import { useElementHeight } from "~/features/chat/use-element-height";
import { useBotActivityStore } from "~/state/bot-activity-store";
import { useBotComputerStore } from "~/state/bot-computer-store";
import { useBotDetailsStore } from "~/state/bot-details-store";

const chatColumnStyle: CSSProperties = {
  "--chat-header-height": "var(--workspace-topbar-height)",
};

export function BotChat({ bot }: { bot: Bot }) {
  const chat = useBotChat(bot);
  const composerOverlay = useElementHeight();
  const detailsOpen = useBotDetailsStore((state) => state.open);
  const showActivity = useBotActivityStore((state) => state.show);
  const computerOpen = useBotComputerStore((state) => state.openBotId === bot.id);

  useCloseComputerOnLeave(bot.id);

  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <BotTitlebarControls />
        <div
          className="flex min-h-0 min-w-0 flex-1 flex-col overflow-clip"
          data-chat-column
          style={chatColumnStyle}
        >
          <BotChatHeader bot={bot} />
          <ChatCanvas
            sessionId={bot.sessionId}
            session={chat.session}
            items={chat.items}
            itemsLoaded={chat.itemsLoaded}
            error={chat.error}
            composerOverlay={composerOverlay}
            showActivity={showActivity}
            composer={
              <ChatComposer
                key={bot.sessionId}
                sessionId={bot.sessionId}
                session={chat.session}
                items={chat.items}
                bot={bot}
              />
            }
          />
        </div>
        {detailsOpen ? <BotDetailsPanel bot={bot} /> : null}
        {computerOpen ? <BotComputerOverlay bot={bot} /> : null}
      </div>
    </SidebarInset>
  );
}
