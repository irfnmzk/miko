import { CheckIcon, CopyIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { useCopied } from "~/features/computers/use-copied";

export function CopyBlock({ label, text }: { label: string; text: string }) {
  const copy = useCopied();
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium text-muted-foreground">{label}</span>
        <Button
          type="button"
          size="icon-sm"
          variant="ghost"
          aria-label={`Copy ${label}`}
          onClick={() => copy.run(text)}
        >
          {copy.copied ? <CheckIcon /> : <CopyIcon />}
        </Button>
      </div>
      <pre className="max-h-56 overflow-auto rounded-lg border border-border/60 bg-card/40 px-3 py-2.5 font-mono text-xs whitespace-pre text-foreground select-text">
        {text}
      </pre>
    </div>
  );
}
