import { cn } from "~/lib/utils";

export function CreditsBar({ label, percent }: { label: string; percent: number }) {
  return (
    <div
      role="meter"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-muted"
    >
      <div
        className={cn("h-full rounded-full", percent >= 90 ? "bg-warning" : "bg-primary")}
        style={{ width: `${Math.min(Math.max(percent, 0), 100)}%` }}
      />
    </div>
  );
}
