import { FileXIcon } from "lucide-react";

export function PageNotFound({ file }: { file: string }) {
  return (
    <div className="flex min-w-0 items-center gap-2 rounded-lg border border-dashed border-border px-3 py-2.5 text-xs text-muted-foreground">
      <FileXIcon className="size-3.5 shrink-0" />
      <span className="shrink-0">Page not found</span>
      <span className="min-w-0 truncate font-mono">{file}</span>
    </div>
  );
}
