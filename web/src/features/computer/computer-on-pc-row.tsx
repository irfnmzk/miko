import { MonitorIcon } from "lucide-react";

export function ComputerOnPCRow() {
  return (
    <div className="flex min-w-0 items-center gap-2">
      <MonitorIcon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
      <span className="min-w-0 flex-1 text-sm text-muted-foreground">
        Works on your PC. Its browser opens there.
      </span>
    </div>
  );
}
