import { AppWindowIcon, ArrowLeftIcon, ArrowRightIcon, RotateCwIcon } from "lucide-react";

import type { BrowserInput } from "~/api/types";
import {
  BrowserInputBack,
  BrowserInputForward,
  BrowserInputNavigate,
  BrowserInputReload,
} from "~/api/types";
import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { BrowserAddressField } from "~/features/computer/browser-address-field";
import { useBrowserWindow } from "~/features/computer/use-browser-window";

export function BrowserToolbar({
  botId,
  url,
  visible,
  send,
}: {
  botId: string;
  url: string;
  visible: boolean;
  send: (input: BrowserInput) => void;
}) {
  const browserWindow = useBrowserWindow(botId, visible);

  return (
    <div className="flex flex-col gap-1 px-2 py-1.5">
      <div className="flex min-w-0 items-center gap-1">
        <Button
          size="icon-xs"
          variant="ghost-muted"
          aria-label="Back"
          onClick={() => send({ type: BrowserInputBack })}
        >
          <ArrowLeftIcon />
        </Button>
        <Button
          size="icon-xs"
          variant="ghost-muted"
          aria-label="Forward"
          onClick={() => send({ type: BrowserInputForward })}
        >
          <ArrowRightIcon />
        </Button>
        <Button
          size="icon-xs"
          variant="ghost-muted"
          aria-label="Reload"
          onClick={() => send({ type: BrowserInputReload })}
        >
          <RotateCwIcon />
        </Button>
        <BrowserAddressField
          url={url}
          onNavigate={(target) => send({ type: BrowserInputNavigate, url: target })}
        />
        <Button
          size="compact"
          variant={visible ? "default" : "outline"}
          aria-pressed={visible}
          disabled={browserWindow.switching}
          onClick={() => void browserWindow.toggle()}
        >
          {browserWindow.switching ? <Spinner size="xs" /> : <AppWindowIcon />}
          <span className="max-sm:hidden">{visible ? "Hide window" : "Show window"}</span>
        </Button>
      </div>
      {browserWindow.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {browserWindow.error}
        </p>
      ) : null}
    </div>
  );
}
