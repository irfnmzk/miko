import { MoonIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { ComputerWaking } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Spinner } from "~/components/ui/spinner";
import { useWakeComputer } from "~/features/computer/use-wake-computer";
import { cn } from "~/lib/utils";

export function ComputerSleeping({ bot, className }: { bot: Bot; className?: string }) {
  const { requested, error, wake } = useWakeComputer(bot.id);
  const waking = requested || bot.computer === ComputerWaking;
  const problem = error ?? (waking ? null : bot.computerProblem || null);

  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center gap-3 rounded-lg border border-border bg-muted px-4 text-center",
        className,
      )}
    >
      <MoonIcon aria-hidden className="size-5 text-muted-foreground" />
      <p className="text-sm text-muted-foreground">
        {waking ? bot.computerStep || "Waking up the computer…" : "The computer is sleeping"}
      </p>
      <Button size="compact" variant="outline" disabled={waking} onClick={() => void wake()}>
        {waking ? <Spinner size="xs" /> : null}
        {waking ? "Waking up" : "Wake up"}
      </Button>
      {problem ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {problem}
        </p>
      ) : null}
    </div>
  );
}
