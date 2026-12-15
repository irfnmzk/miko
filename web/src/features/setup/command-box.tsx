import { CheckIcon, CopyIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { useCopied } from "~/features/computers/use-copied";

export function CommandBox({ command, label }: { command: string; label: string }) {
  const copy = useCopied();
  return (
    <div className="flex items-start gap-2 rounded-lg border border-border/60 bg-card/40 px-3 py-2">
      <code className="min-w-0 flex-1 py-1 font-mono text-xs break-all text-foreground select-text">
        {command}
      </code>
      <Button
        type="button"
        size="icon-sm"
        variant="ghost"
        aria-label={copy.copied ? "Copied" : label}
        onClick={() => copy.run(command)}
      >
        {copy.copied ? <CheckIcon /> : <CopyIcon />}
      </Button>
    </div>
  );
}
