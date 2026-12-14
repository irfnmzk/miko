import { ClipboardNotice } from "~/features/computer/clipboard-notice";
import { RemoteScreenTools } from "~/features/computer/remote-screen-tools";
import { screenStatusLabel } from "~/features/computer/screen-status";
import { useBotScreen } from "~/features/computer/use-bot-screen";
import { useTouchScreenTools } from "~/features/computer/use-touch-screen-tools";

export function BotScreenView({ botId, control }: { botId: string; control: boolean }) {
  const tools = useTouchScreenTools();
  const screen = useBotScreen(botId, control, control && tools.zoomed);
  const statusLabel = screenStatusLabel(screen.status);

  return (
    <>
      <div ref={screen.containerRef} className="absolute inset-0" />
      {statusLabel === "" ? null : (
        <p className="pointer-events-none absolute inset-0 flex items-center justify-center px-4 text-center text-xs text-muted-foreground">
          {statusLabel}
        </p>
      )}
      {control && tools.touch ? (
        <RemoteScreenTools
          zoomed={tools.zoomed}
          onToggleZoom={tools.toggleZoom}
          sendKeysym={screen.sendKeysym}
          onPaste={() => void screen.pasteFromDevice()}
        />
      ) : null}
      {screen.clipboardNotice ? <ClipboardNotice text={screen.clipboardNotice} /> : null}
    </>
  );
}
