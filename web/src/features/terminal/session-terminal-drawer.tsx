import { TerminalDrawer } from "~/features/terminal/terminal-drawer";
import { cn } from "~/lib/utils";
import { useTerminalStore } from "~/state/terminal-store";

export function SessionTerminalDrawer({
  sessionId,
  active,
  composerHeight,
}: {
  sessionId: string;
  active: boolean;
  composerHeight: number;
}) {
  const open = useTerminalStore((state) => state.openBySession[sessionId] === true);
  const visible = active && open;
  return (
    <div
      className={cn(
        "grid shrink-0 overflow-clip",
        active ? (visible ? "grid-rows-[1fr]" : "grid-rows-[0fr]") : "hidden",
      )}
      data-session-terminal-drawer={sessionId}
    >
      <div className="min-h-0 overflow-clip">
        <TerminalDrawer sessionId={sessionId} visible={visible} composerHeight={composerHeight} />
      </div>
    </div>
  );
}
