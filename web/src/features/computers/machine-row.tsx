import { CloudIcon, MonitorIcon, ServerIcon } from "lucide-react";

import type { Machine } from "~/api/types";
import { MachineLocal } from "~/api/types";
import { MachineRowMenu } from "~/features/computers/machine-row-menu";
import { MachineStatusLabel } from "~/features/computers/machine-status-label";
import {
  capacityText,
  isCloud,
  isOverAssigned,
  machineAddress,
} from "~/features/computers/machine-text";
import { useMachineRow } from "~/features/computers/use-machine-row";
import { cn } from "~/lib/utils";

export function MachineRow({ machine, manage }: { machine: Machine; manage: boolean }) {
  const row = useMachineRow(machine.id, manage);
  const local = machine.kind === MachineLocal;
  const cloud = isCloud(machine);
  const Icon = cloud ? CloudIcon : local ? MonitorIcon : ServerIcon;
  const problem = row.check?.online === false ? row.check.message : "";

  return (
    <li className="flex min-w-0 items-center gap-3 bg-muted/40 px-4 py-3">
      <Icon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{machine.name}</span>
        <span className="truncate text-xs text-muted-foreground">
          {machineAddress(machine)}
          {cloud ? null : (
            <>
              {" · "}
              <span className={cn(isOverAssigned(machine) && "text-warning")}>
                {capacityText(machine)}
              </span>
            </>
          )}
        </span>
        {problem || row.note || row.error ? (
          <span
            role={row.error ? "alert" : undefined}
            title={problem || undefined}
            className={cn(
              "truncate text-xs",
              row.error ? "text-destructive-foreground" : "text-muted-foreground/80",
            )}
          >
            {row.error ?? row.note ?? problem}
          </span>
        ) : null}
      </span>
      {manage ? <MachineStatusLabel check={row.check} local={local} /> : null}
      {manage && !cloud ? (
        <MachineRowMenu
          name={machine.name}
          busy={row.busy}
          onCleanImages={row.cleanImages}
          onRemove={local ? null : row.remove}
        />
      ) : null}
    </li>
  );
}
