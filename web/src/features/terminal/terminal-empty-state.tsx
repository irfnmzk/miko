import { Button } from "~/components/ui/button";

export function TerminalEmptyState({ onNewTerminal }: { onNewTerminal: () => void }) {
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 px-4 py-6 text-center text-sm text-muted-foreground">
      <p>No terminals for this session yet.</p>
      <Button size="xs" variant="outline" onClick={onNewTerminal}>
        New Terminal
      </Button>
    </div>
  );
}
