import type { CardCommand as Command } from "~/api/types";

export function CardCommand({ command }: { command: Command }) {
  return (
    <div className="flex w-full min-w-0 flex-col gap-1">
      <pre className="max-h-60 w-full overflow-auto rounded-lg border border-border bg-background px-2.5 py-2 font-mono text-xs whitespace-pre-wrap text-foreground select-text [overflow-wrap:anywhere]">
        {command.line}
      </pre>
      {command.directory === "" ? null : (
        <p className="text-xs text-muted-foreground select-text [overflow-wrap:anywhere]">
          in {command.directory}
        </p>
      )}
    </div>
  );
}
