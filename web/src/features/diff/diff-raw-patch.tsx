import { cn } from "~/lib/utils";

export function DiffRawPatch({
  text,
  reason,
  wordWrap,
}: {
  text: string;
  reason: string;
  wordWrap: boolean;
}) {
  return (
    <div className="min-h-0 flex-1 overflow-auto p-2">
      <div className="space-y-2">
        <p className="text-2xs text-muted-foreground/75">{reason}</p>
        <pre
          className={cn(
            "max-h-[72vh] rounded-md border border-border/70 bg-background/70 p-3 font-mono text-2xs leading-relaxed text-muted-foreground/90",
            wordWrap ? "overflow-auto whitespace-pre-wrap wrap-break-word" : "overflow-auto",
          )}
        >
          {text}
        </pre>
      </div>
    </div>
  );
}
