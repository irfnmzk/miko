import { KeyboardIcon, ZoomInIcon, ZoomOutIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { useRemoteKeyboard } from "~/features/computer/use-remote-keyboard";

export function RemoteScreenTools({
  zoomed,
  onToggleZoom,
  sendKeysym,
}: {
  zoomed: boolean;
  onToggleZoom: () => void;
  sendKeysym: (keysym: number) => void;
}) {
  const keyboard = useRemoteKeyboard(sendKeysym);

  return (
    <div className="absolute right-3 bottom-[calc(env(safe-area-inset-bottom)+0.75rem)] flex gap-2">
      <textarea
        ref={keyboard.inputRef}
        aria-label="Type on the bot's screen"
        autoCapitalize="off"
        autoComplete="off"
        autoCorrect="off"
        spellCheck={false}
        className="pointer-events-none absolute size-px opacity-0"
      />
      <Button
        size="icon"
        variant="outline"
        aria-label={zoomed ? "Fit the screen" : "Zoom in"}
        aria-pressed={zoomed}
        className="shadow-sm"
        onClick={onToggleZoom}
      >
        {zoomed ? <ZoomOutIcon /> : <ZoomInIcon />}
      </Button>
      <Button
        size="icon"
        variant="outline"
        aria-label="Open the keyboard"
        className="shadow-sm"
        onClick={keyboard.openKeyboard}
      >
        <KeyboardIcon />
      </Button>
    </div>
  );
}
