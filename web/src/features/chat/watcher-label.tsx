import { EyeIcon } from "lucide-react";

export function WatcherLabel({ name }: { name: string }) {
  return (
    <p
      data-watcher-label=""
      className="mb-0.5 flex min-w-0 items-center gap-1.5 ps-1 text-xs text-muted-foreground"
    >
      <EyeIcon aria-hidden className="size-3.5 shrink-0" />
      <span className="min-w-0 truncate">Watcher · {name}</span>
    </p>
  );
}
