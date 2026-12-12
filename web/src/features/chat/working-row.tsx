import { WorkingTimer } from "~/features/chat/working-timer";

export function WorkingRow({ startedAt }: { startedAt: string }) {
  return (
    <div className="border-b border-border/60 pb-2 pt-1">
      <div className="flex h-6 min-w-0 items-baseline gap-2 px-1 text-sm leading-relaxed text-muted-foreground tabular-nums">
        <span role="status" className="relative shrink-0 overflow-hidden whitespace-nowrap">
          Working for <WorkingTimer startedAt={startedAt} />
        </span>
      </div>
    </div>
  );
}
