export function ToolArguments({ arguments: text }: { arguments: string }) {
  return (
    <details className="-mt-1 w-full min-w-0 text-xs text-muted-foreground">
      <summary className="cursor-pointer select-none">Details</summary>
      <pre className="mt-1.5 max-h-60 overflow-auto rounded-lg border border-border bg-background px-2.5 py-2 font-mono text-xs whitespace-pre-wrap text-foreground [overflow-wrap:anywhere]">
        {text}
      </pre>
    </details>
  );
}
