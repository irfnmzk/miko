import { Spinner } from "~/components/ui/spinner";

export function ReplyingRow() {
  return (
    <div className="flex h-6 min-w-0 items-center gap-2 px-1 text-sm text-muted-foreground">
      <Spinner size="sm" className="shrink-0" />
      <span role="status">Working…</span>
    </div>
  );
}
