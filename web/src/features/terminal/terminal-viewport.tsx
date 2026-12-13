import { useTerminalViewport } from "~/features/terminal/use-terminal-viewport";
import { cn } from "~/lib/utils";

export function TerminalViewport({
  sessionId,
  terminalId,
  visible,
}: {
  sessionId: string;
  terminalId: string;
  visible: boolean;
}) {
  const containerRef = useTerminalViewport({ sessionId, terminalId, visible });
  return (
    <div
      className={cn("absolute inset-0", !visible && "invisible")}
      aria-hidden={!visible}
      data-terminal-viewport={terminalId}
    >
      <div
        ref={containerRef}
        tabIndex={-1}
        className="relative h-full w-full overflow-hidden bg-(--terminal-background)"
      />
    </div>
  );
}
