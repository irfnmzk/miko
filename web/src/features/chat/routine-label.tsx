import { RepeatIcon } from "lucide-react";

export function RoutineLabel({ name }: { name: string }) {
  return (
    <p className="-mb-2 flex min-w-0 items-center gap-1.5 text-2xs text-muted-foreground">
      <RepeatIcon aria-hidden className="size-3 shrink-0" />
      <span className="min-w-0 truncate">Routine · {name}</span>
    </p>
  );
}
