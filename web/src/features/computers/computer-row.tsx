import { BoxIcon } from "lucide-react";

import type { Bot, Computer } from "~/api/types";
import { ComputerReleased } from "~/api/types";
import { ComputerBots } from "~/features/computers/computer-bots";
import { ComputerRowMenu } from "~/features/computers/computer-row-menu";
import { canJoinAgain, computerSize, computerStatusText } from "~/features/computers/computer-text";
import { useComputerRow } from "~/features/computers/use-computer-row";

export function ComputerRow({ computer, bots }: { computer: Computer; bots: Bot[] }) {
  const row = useComputerRow(computer.id);
  const resizable = !computer.standalone && computer.status !== ComputerReleased;

  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <BoxIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{computer.name}</span>
        <span className="truncate text-xs text-muted-foreground">
          {computerSize(computer)}
          {bots.length === 0 ? " · No bots" : ""}
        </span>
        <ComputerBots bots={bots} />
        {row.error || computer.problem ? (
          <span role="alert" className="truncate text-xs text-destructive-foreground">
            {row.error ?? computer.problem}
          </span>
        ) : null}
      </span>
      <span className="shrink-0 text-xs text-muted-foreground">{computerStatusText(computer)}</span>
      <ComputerRowMenu
        name={computer.name}
        busy={row.busy}
        onResize={resizable ? row.resize : null}
        onJoinAgain={canJoinAgain(computer) ? row.joinAgain : null}
        onDelete={row.remove}
      />
    </li>
  );
}
