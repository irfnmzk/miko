import { MoonIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { ComputerWaking } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { useWakeComputer } from "~/features/computer/use-wake-computer";

export function ComputerSleepingRow({ bot }: { bot: Bot }) {
  const { requested, error, wake } = useWakeComputer(bot.id);
  const waking = requested || bot.computer === ComputerWaking;
  const problem = error ?? (waking ? null : bot.computerProblem || null);

  return (
    <div className="flex flex-col gap-1">
      <div className="flex min-w-0 items-center gap-2">
        <MoonIcon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
        <span className="min-w-0 flex-1 truncate text-sm text-muted-foreground">
          {waking ? bot.computerStep || "Waking up…" : "Sleeping"}
        </span>
        <Button size="compact" variant="outline" disabled={waking} onClick={() => void wake()}>
          {waking ? <Spinner size="xs" /> : null}
          Wake up
        </Button>
      </div>
      {problem ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {problem}
        </p>
      ) : null}
    </div>
  );
}
