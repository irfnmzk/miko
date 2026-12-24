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
import { SidePanelSlot } from "~/features/panel/side-panel-slot";
import { useVisualViewport } from "~/lib/use-visual-viewport";
import { useSidePanelSlot } from "~/features/panel/use-side-panel-slot";
import { TaskDraftPane } from "~/features/tasks/task-draft-pane";
import { ThreadPane } from "~/features/threads/thread-pane";
import { useBotActivityStore } from "~/state/bot-activity-store";
import { useBotComputerStore } from "~/state/bot-computer-store";
import { useBotDetailsStore } from "~/state/bot-details-store";
import { botDraft, saveBotDraft } from "~/state/bot-draft-store";

const chatColumnStyle: CSSProperties = {
  "--chat-header-height": "var(--workspace-topbar-height)",
};

function botSidePanel(bot: Bot, key: string) {
  const [kind, id = ""] = key.split(":");
  if (kind === "thread") return <ThreadPane key={id} bot={bot} threadId={id} />;
  if (kind === "draft") return <TaskDraftPane key={id} bot={bot} draft={id} />;
  return <BotDetailsPanel bot={bot} />;
}

function sidePanelKey(threadId: string | null, draft: string | null, detailsOpen: boolean) {
  if (threadId !== null) return `thread:${threadId}`;
  if (draft !== null) return `draft:${draft}`;
  return detailsOpen ? "details" : null;
}

export function BotChat({
  bot,
  threadId,
  draft,
}: {
  bot: Bot;
  threadId: string | null;
  draft: string | null;
}) {
  const sidePaneOpen = threadId !== null || draft !== null;
  const detailsOpen = useBotDetailsStore((state) => state.open);
  const panel = useSidePanelSlot(sidePanelKey(threadId, draft, detailsOpen));
  const chat = useBotChat(bot);
  const composerOverlay = useElementHeight();
  const showActivity = useBotActivityStore((state) => state.show);
  const computerOpen = useBotComputerStore((state) => state.openBotId === bot.id);

  useCloseComputerOnLeave(bot.id);
  useVisualViewport();

  return (
    <SidebarInset className="h-[var(--visual-viewport-height,100svh)] min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        {sidePaneOpen ? null : <BotTitlebarControls />}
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
                initialContent={botDraft(bot.sessionId)}
                onContentChange={(change) =>
                  saveBotDraft(bot.sessionId, change.isEmpty ? null : change.content)
                }
              />
            }
          />
        </div>
        <SidePanelSlot phase={panel.phase} settle={panel.settle}>
          {panel.shownKey === null ? null : botSidePanel(bot, panel.shownKey)}
        </SidePanelSlot>
        {computerOpen ? <BotComputerOverlay bot={bot} /> : null}
      </div>
    </SidebarInset>
  );
}
