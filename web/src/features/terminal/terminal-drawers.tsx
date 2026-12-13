import { SessionTerminalDrawer } from "~/features/terminal/session-terminal-drawer";
import { useMountedTerminalSessions } from "~/features/terminal/use-mounted-terminal-sessions";

export function TerminalDrawers({
  activeSessionId,
  composerHeight,
}: {
  activeSessionId: string;
  composerHeight: number;
}) {
  const mountedSessionIds = useMountedTerminalSessions(activeSessionId);
  return mountedSessionIds.map((sessionId) => (
    <SessionTerminalDrawer
      key={sessionId}
      sessionId={sessionId}
      active={sessionId === activeSessionId}
      composerHeight={sessionId === activeSessionId ? composerHeight : 0}
    />
  ));
}
