import type { CSSProperties } from "react";

import { SidebarInset } from "~/components/ui/sidebar-inset";
import { ChatComposer } from "~/features/chat/chat-composer";
import { ChatHeader } from "~/features/chat/chat-header";
import { MessagesTimeline } from "~/features/chat/messages-timeline";
import { useElementHeight } from "~/features/chat/use-element-height";
import { useSessionChat } from "~/features/chat/use-session-chat";
import { useDiffToggleShortcut } from "~/features/diff/use-diff-toggle-shortcut";
import { FilePickerDialog } from "~/features/files/file-picker-dialog";
import { useFilePickerShortcut } from "~/features/files/use-file-picker-shortcut";
import { PanelToggleControls } from "~/features/panel/panel-toggle-controls";
import { RightPanel } from "~/features/panel/right-panel";
import { sessionRootLabel } from "~/features/panel/session-root-label";
import { sessionDisplayTitle } from "~/features/sidebar/session-title";
import { TerminalDrawers } from "~/features/terminal/terminal-drawers";
import { useTerminalToggleShortcut } from "~/features/terminal/use-terminal-toggle-shortcut";
import { collapsedSidebarTitlebarInsetClassName } from "~/lib/workspace-titlebar";
import { cn } from "~/lib/utils";
import { useProject } from "~/state/projects-store";
import { useRightPanelStore } from "~/state/right-panel-store";

const chatColumnStyle: CSSProperties = {
  "--chat-header-height": "var(--workspace-topbar-height)",
};

export function ChatView({ sessionId }: { sessionId: string }) {
  const chat = useSessionChat(sessionId);
  const composerOverlay = useElementHeight();
  const project = useProject(chat.session?.projectId ?? "");
  const running = chat.session?.running ?? false;
  const title = chat.session ? sessionDisplayTitle(chat.session) : "New session";
  const panelOpen = useRightPanelStore((state) => state.openBySession[sessionId] ?? false);
  useDiffToggleShortcut(sessionId);
  useFilePickerShortcut();
  useTerminalToggleShortcut(sessionId);
  const rootLabel = chat.session ? sessionRootLabel(chat.session, project) : title;

  return (
    <SidebarInset className="h-svh min-h-0 overflow-hidden overscroll-y-none md:h-dvh">
      <div className="relative flex min-h-0 min-w-0 flex-1 overflow-hidden bg-background">
        <div
          className="flex min-h-0 min-w-0 flex-1 flex-col overflow-x-hidden"
          data-chat-column
          style={chatColumnStyle}
        >
          <header
            data-chat-header
            className={cn(
              "relative flex h-[var(--workspace-topbar-height)] min-h-[var(--workspace-topbar-height)] shrink-0 items-center bg-background pl-(--workspace-gutter-start) pr-(--workspace-gutter-end)",
              collapsedSidebarTitlebarInsetClassName,
            )}
          >
            <ChatHeader project={project} title={title} />
            <PanelToggleControls sessionId={sessionId} />
          </header>
          <div className="relative flex min-h-0 min-w-0 flex-1" data-chat-canvas>
            <div className="relative flex min-h-0 flex-1 flex-col bg-background">
              {chat.itemsLoaded ? (
                <MessagesTimeline
                  key={sessionId}
                  sessionId={sessionId}
                  items={chat.items}
                  running={running}
                  error={chat.error}
                  bottomInset={composerOverlay.height}
                />
              ) : null}
            </div>
            <div
              ref={composerOverlay.measureRef}
              className="pointer-events-none absolute inset-x-0 bottom-0 z-20 pt-1.5 sm:pt-2"
              data-chat-composer-overlay="true"
            >
              <div className="chat-composer-lane w-full">
                <div
                  className="group/composer-stack pointer-events-auto relative z-10 mx-auto w-full max-w-(--chat-content-max-width)"
                  data-chat-composer-stack="true"
                >
                  <div className="relative z-10">
                    <ChatComposer
                      key={sessionId}
                      sessionId={sessionId}
                      session={chat.session}
                      items={chat.items}
                    />
                    <div
                      aria-hidden
                      className="h-[calc(env(safe-area-inset-bottom)+1rem)] sm:h-[calc(env(safe-area-inset-bottom)+1.25rem)]"
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>
          <TerminalDrawers activeSessionId={sessionId} composerHeight={composerOverlay.height} />
        </div>
        {panelOpen && chat.session ? (
          <RightPanel
            key={sessionId}
            session={chat.session}
            items={chat.items}
            rootLabel={rootLabel}
          />
        ) : null}
      </div>
      <FilePickerDialog sessionId={sessionId} groupLabel={rootLabel} />
    </SidebarInset>
  );
}
