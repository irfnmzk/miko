import type { CSSProperties } from "react";

import { SidebarInset } from "~/components/ui/sidebar-inset";
import { ChatCanvas } from "~/features/chat/chat-canvas";
import { ChatHeader } from "~/features/chat/chat-header";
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
          <ChatCanvas
            sessionId={sessionId}
            session={chat.session}
            items={chat.items}
            itemsLoaded={chat.itemsLoaded}
            error={chat.error}
            composerOverlay={composerOverlay}
          />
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
