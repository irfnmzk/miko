import { cn } from "~/lib/utils";

export function ThreadPaneNotes({ notes, className }: { notes: string; className?: string }) {
  const text = notes.trim();
  if (text === "") return null;

  return (
    <p
      dir="auto"
      className={cn(
        "mt-1 text-sm whitespace-pre-wrap text-muted-foreground [overflow-wrap:anywhere]",
        className,
      )}
    >
      {text}
    </p>
  );
}
