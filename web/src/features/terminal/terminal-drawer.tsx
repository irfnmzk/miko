import { ResizeHandle } from "~/components/ui/resize-handle";
import { TerminalEmptyState } from "~/features/terminal/terminal-empty-state";
import { TerminalFloatingActions } from "~/features/terminal/terminal-floating-actions";
import { TerminalSidebar } from "~/features/terminal/terminal-sidebar";
import { TerminalViewport } from "~/features/terminal/terminal-viewport";
import {
  dragHeightProperty,
  useTerminalDrawerHeight,
} from "~/features/terminal/use-terminal-drawer-height";
import { useTerminalDrawer } from "~/features/terminal/use-terminal-drawer";
import { cn } from "~/lib/utils";

export function TerminalDrawer({
  sessionId,
  visible,
  composerHeight,
}: {
  sessionId: string;
  visible: boolean;
  composerHeight: number;
}) {
  const drawer = useTerminalDrawer(sessionId);
  const drawerHeight = useTerminalDrawerHeight({ composerHeight, visible });
  const hasSidebar = drawer.terminals.length > 1;

  return (
    <aside
      ref={drawerHeight.drawerRef}
      data-terminal-drawer
      className="relative z-45 flex min-w-0 shrink-0 flex-col overflow-hidden border-t border-border/80 bg-background"
      style={{ height: `var(${dragHeightProperty}, ${drawerHeight.height}px)` }}
    >
      <ResizeHandle edge="top" handlers={drawerHeight.handlers} label="Resize terminal" />
      {drawer.terminals.length === 0 ? (
        <TerminalEmptyState onNewTerminal={drawer.newTerminal} />
      ) : (
        <>
          {hasSidebar ? null : (
            <TerminalFloatingActions
              onNewTerminal={drawer.newTerminal}
              onCloseTerminal={drawer.closeActive}
            />
          )}
          <div className="min-h-0 w-full flex-1">
            <div
              className={cn(
                "flex h-full min-h-0 bg-(--terminal-background)",
                hasSidebar && "gap-1.5",
              )}
            >
              <div className="relative min-w-0 flex-1">
                {drawer.terminals.map((terminal) => (
                  <TerminalViewport
                    key={terminal.id}
                    sessionId={sessionId}
                    terminalId={terminal.id}
                    visible={visible && terminal.id === drawer.activeId}
                  />
                ))}
              </div>
              {hasSidebar ? (
                <TerminalSidebar
                  terminals={drawer.terminals}
                  activeId={drawer.activeId}
                  onSelect={drawer.select}
                  onNewTerminal={drawer.newTerminal}
                  onClose={drawer.close}
                />
              ) : null}
            </div>
          </div>
        </>
      )}
    </aside>
  );
}
