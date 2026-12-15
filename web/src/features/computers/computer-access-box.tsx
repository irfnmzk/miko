import { CheckIcon, CopyIcon } from "lucide-react";

import type { ComputerAccess } from "~/api/types";
import { Button } from "~/components/ui/button";
import { useCopied } from "~/features/computers/use-copied";

export function ComputerAccessBox({ access }: { access: ComputerAccess | null }) {
  const copy = useCopied();
  return (
    <div className="flex flex-col gap-2 rounded-lg border border-border/60 bg-card/40 px-3 py-2.5">
      <span className="text-sm text-foreground">
        On that computer, run this once so miko can sign in. It needs SSH and Docker or Podman.
      </span>
      <div className="flex items-start gap-2">
        <code className="min-w-0 flex-1 font-mono text-xs break-all text-muted-foreground select-text">
          {access?.command ?? "…"}
        </code>
        <Button
          type="button"
          size="icon-sm"
          variant="ghost"
          aria-label="Copy command"
          disabled={access === null}
          onClick={() => {
            if (access) copy.run(access.command);
          }}
        >
          {copy.copied ? <CheckIcon /> : <CopyIcon />}
        </Button>
      </div>
    </div>
  );
}
