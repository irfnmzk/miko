import { ClockIcon, PauseIcon, PlayIcon } from "lucide-react";

import type { Routine } from "~/api/types";
import { Button } from "~/components/ui/button";
import { RoutineRowMenu } from "~/features/routines/routine-row-menu";
import { useRoutineActions } from "~/features/routines/use-routine-actions";
import { cn } from "~/lib/utils";

export function RoutineRow({ routine }: { routine: Routine }) {
  const actions = useRoutineActions(routine);

  return (
    <li className="flex flex-col">
      <div className="flex min-w-0 items-center gap-1 rounded-md py-1 pr-1 pl-2 hover:bg-accent">
        <div
          className={cn("flex min-w-0 flex-1 items-center gap-2", routine.paused && "opacity-50")}
          title={routine.instructions}
        >
          <ClockIcon aria-label="Routine" className="size-3.5 shrink-0 text-muted-foreground" />
          <span className="min-w-0 flex-1 truncate text-sm text-foreground">{routine.name}</span>
          <span className="shrink-0 text-xs text-muted-foreground">{routine.schedule}</span>
        </div>
        <Button
          size="icon-xs"
          variant="ghost-muted"
          aria-label={routine.paused ? `Resume ${routine.name}` : `Pause ${routine.name}`}
          onClick={() => void actions.togglePaused()}
        >
          {routine.paused ? <PlayIcon /> : <PauseIcon />}
        </Button>
        <RoutineRowMenu
          name={routine.name}
          onRunNow={() => void actions.runNow()}
          onDelete={() => void actions.remove()}
        />
      </div>
      {actions.error ? (
        <p role="alert" className="px-2 text-xs text-destructive-foreground">
          {actions.error}
        </p>
      ) : null}
    </li>
  );
}
