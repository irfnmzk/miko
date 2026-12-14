import { screenStatusLabel } from "~/features/computer/screen-status";
import { useBotScreen } from "~/features/computer/use-bot-screen";

export function BotScreenView({ botId, control }: { botId: string; control: boolean }) {
  const screen = useBotScreen(botId, control);
  const statusLabel = screenStatusLabel(screen.status);

  return (
    <>
      <div ref={screen.containerRef} className="absolute inset-0" />
      {statusLabel === "" ? null : (
        <p className="pointer-events-none absolute inset-0 flex items-center justify-center px-4 text-center text-xs text-muted-foreground">
          {statusLabel}
        </p>
      )}
    </>
  );
}
