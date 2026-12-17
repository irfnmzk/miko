import { EyeIcon, PauseIcon, PlayIcon } from "lucide-react";

import type { Watcher } from "~/api/types";
import { Button } from "~/components/ui/button";
import { useWatcherActions } from "~/features/watchers/use-watcher-actions";
import { WatcherRowMenu } from "~/features/watchers/watcher-row-menu";
import { watcherNote, watcherNoteIsWarning } from "~/features/watchers/watcher-status";
import { cn } from "~/lib/utils";

export function WatcherRow({ watcher }: { watcher: Watcher }) {
  const actions = useWatcherActions(watcher);
  const note = watcherNote(watcher);

  return (
    <li className="flex flex-col">
      <div className="flex min-w-0 items-center gap-1 rounded-md py-1 pr-1 pl-2 hover:bg-accent">
        <div
          className={cn("flex min-w-0 flex-1 items-center gap-2", watcher.paused && "opacity-50")}
          title={watcher.instruction}
        >
          <EyeIcon aria-label="Watcher" className="size-3.5 shrink-0 text-muted-foreground" />
          <span className="min-w-0 flex-1 truncate text-sm text-foreground">{watcher.name}</span>
          <span className="shrink-0 text-xs text-muted-foreground">Watching</span>
        </div>
        <Button
          size="icon-xs"
          variant="ghost-muted"
          aria-label={watcher.paused ? `Resume ${watcher.name}` : `Pause ${watcher.name}`}
          onClick={() => void actions.togglePaused()}
        >
          {watcher.paused ? <PlayIcon /> : <PauseIcon />}
        </Button>
        <WatcherRowMenu name={watcher.name} onDelete={() => void actions.remove()} />
      </div>
      {note ? (
        <p
          className={cn(
            "line-clamp-2 px-2 text-xs",
            watcherNoteIsWarning(watcher) ? "text-warning-foreground" : "text-muted-foreground",
          )}
        >
          {note}
        </p>
      ) : null}
      {actions.error ? (
        <p role="alert" className="px-2 text-xs text-destructive-foreground">
          {actions.error}
        </p>
      ) : null}
    </li>
  );
}
