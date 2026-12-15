import type { ComputerCheck } from "~/api/types";
import { cn } from "~/lib/utils";

function statusOf(check: ComputerCheck | null, builtIn: boolean): { text: string; dot: string } {
  if (check === null) return { text: "Checking…", dot: "bg-muted-foreground/50" };
  if (check.online) return { text: "Online", dot: "bg-success" };
  if (builtIn) return { text: "Not set up", dot: "bg-warning" };
  return { text: "Offline", dot: "bg-destructive" };
}

export function ComputerStatusLabel({
  check,
  builtIn,
}: {
  check: ComputerCheck | null;
  builtIn: boolean;
}) {
  const status = statusOf(check, builtIn);
  return (
    <span className="inline-flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground">
      <span aria-hidden className={cn("size-1.5 rounded-full", status.dot)} />
      {status.text}
    </span>
  );
}
