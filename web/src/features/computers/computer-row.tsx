import { MonitorIcon, ServerIcon, Trash2Icon } from "lucide-react";

import type { Computer } from "~/api/types";
import { ComputerBuiltIn } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ComputerStatusLabel } from "~/features/computers/computer-status-label";
import { computerAddress } from "~/features/computers/computer-text";
import { useComputerRow } from "~/features/computers/use-computer-row";

export function ComputerRow({ computer, bots }: { computer: Computer; bots: string }) {
  const row = useComputerRow(computer.id);
  const builtIn = computer.kind === ComputerBuiltIn;
  const Icon = builtIn ? MonitorIcon : ServerIcon;

  return (
    <li className="flex flex-col gap-1.5 px-4 py-3">
      <div className="flex min-w-0 items-center gap-3">
        <Icon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium text-foreground">{computer.name}</span>
          <span className="truncate text-xs text-muted-foreground">
            {computerAddress(computer)}
          </span>
          <span className="truncate text-xs text-muted-foreground">{bots}</span>
        </span>
        <ComputerStatusLabel check={row.check} builtIn={builtIn} />
        {builtIn ? null : (
          <Button
            size="icon-sm"
            variant="ghost"
            aria-label={`Remove ${computer.name}`}
            disabled={row.removing}
            onClick={row.remove}
          >
            <Trash2Icon />
          </Button>
        )}
      </div>
      {row.check?.online === false && row.check.message ? (
        <p className="ps-8 text-xs text-muted-foreground">{row.check.message}</p>
      ) : null}
      {row.error ? (
        <p role="alert" className="ps-8 text-xs text-destructive-foreground">
          {row.error}
        </p>
      ) : null}
    </li>
  );
}
