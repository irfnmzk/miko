import { elapsedMs, formatWorkingTimer } from "~/lib/durations";
import { useNow } from "~/lib/use-now";

export function WorkingTimer({ startedAt }: { startedAt: string }) {
  const nowMs = useNow(1_000);
  return <span className="tabular-nums">{formatWorkingTimer(elapsedMs(startedAt, nowMs))}</span>;
}
