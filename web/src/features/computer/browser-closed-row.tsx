import { GlobeIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { useStartBrowser } from "~/features/computer/use-start-browser";

export function BrowserClosedRow({ botId, onStarted }: { botId: string; onStarted: () => void }) {
  const { starting, error, start } = useStartBrowser(botId, onStarted);

  return (
    <div className="flex flex-col gap-1">
      <div className="flex min-w-0 items-center gap-2">
        <GlobeIcon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
        <span className="min-w-0 flex-1 truncate text-sm text-muted-foreground">
          Browser closed
        </span>
        <Button size="compact" variant="outline" disabled={starting} onClick={() => void start()}>
          {starting ? <Spinner size="xs" /> : null}
          Open browser
        </Button>
      </div>
      {error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {error}
        </p>
      ) : null}
    </div>
  );
}
