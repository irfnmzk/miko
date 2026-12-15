import { RepeatIcon } from "lucide-react";

export function RoutineLabel({ name }: { name: string }) {
  return (
    <p
      data-routine-label=""
      className="mb-0.5 flex min-w-0 items-center gap-1.5 ps-1 text-xs text-muted-foreground"
    >
      <RepeatIcon aria-hidden className="size-3.5 shrink-0" />
      <span className="min-w-0 truncate">Routine · {name}</span>
    </p>
  );
}
