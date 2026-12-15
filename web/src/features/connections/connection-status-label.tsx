import type { Connection } from "~/api/types";
import { connectionStatusView, type StatusTone } from "~/features/connections/connection-status";
import { cn } from "~/lib/utils";

const dotClassNames: Record<StatusTone, string> = {
  good: "bg-success",
  warning: "bg-warning",
  bad: "bg-destructive",
};

export function ConnectionStatusLabel({ connection }: { connection: Connection }) {
  const view = connectionStatusView(connection);
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
      <span aria-hidden className={cn("size-1.5 rounded-full", dotClassNames[view.tone])} />
      {view.text}
    </span>
  );
}
