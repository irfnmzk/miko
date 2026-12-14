import { CopyIcon, MinusIcon, SquareIcon, XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { sendWindowAction } from "~/features/desktop/desktop-bridge";

export function WindowControls({ maximised }: { maximised: boolean }) {
  return (
    <div
      className="fixed top-[var(--workspace-controls-top)] right-0 z-70 flex h-[var(--workspace-topbar-height)] items-center gap-0.5 pr-2"
      data-no-window-drag
    >
      <Button
        size="icon-sm"
        variant="ghost-muted"
        aria-label="Minimize"
        onClick={() => sendWindowAction("minimise")}
      >
        <MinusIcon />
      </Button>
      <Button
        size="icon-sm"
        variant="ghost-muted"
        aria-label={maximised ? "Restore" : "Maximize"}
        onClick={() => sendWindowAction("toggle-maximise")}
      >
        {maximised ? (
          <CopyIcon className="size-3.5 -scale-x-100" />
        ) : (
          <SquareIcon className="size-3.5" />
        )}
      </Button>
      <Button
        size="icon-sm"
        variant="ghost-muted"
        aria-label="Close"
        className="[:hover,[data-pressed]]:bg-destructive [:hover,[data-pressed]]:text-white"
        onClick={() => sendWindowAction("close")}
      >
        <XIcon />
      </Button>
    </div>
  );
}
