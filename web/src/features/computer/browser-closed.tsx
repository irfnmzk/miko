import { GlobeIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { useStartBrowser } from "~/features/computer/use-start-browser";

export function BrowserClosed({ botId, onStarted }: { botId: string; onStarted: () => void }) {
  const { starting, error, start } = useStartBrowser(botId, onStarted);

  return (
    <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 px-4 text-center">
      <GlobeIcon aria-hidden className="size-5 text-muted-foreground" />
      <p className="text-sm text-muted-foreground">Browser closed</p>
      <Button size="sm" variant="outline" disabled={starting} onClick={() => void start()}>
        {starting ? <Spinner size="xs" /> : null}
        Open browser
      </Button>
      {error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {error}
        </p>
      ) : null}
    </div>
  );
}
