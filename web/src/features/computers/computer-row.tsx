import { BoxIcon, MonitorIcon } from "lucide-react";

import type { Bot, Computer } from "~/api/types";
import { ComputerBots } from "~/features/computers/computer-bots";
import { ComputerRowMenu } from "~/features/computers/computer-row-menu";
import {
  canDelete,
  canJoinAgain,
  canResize,
  computerDetails,
  computerStatusText,
} from "~/features/computers/computer-text";
import { useComputerRow } from "~/features/computers/use-computer-row";
import { useMemberName } from "~/features/members/use-member-name";
import { useMyId } from "~/state/me-store";

export function ComputerRow({ computer, bots }: { computer: Computer; bots: Bot[] }) {
  const row = useComputerRow(computer.id);
  const myId = useMyId();
  const ownerName = useMemberName(computer.ownerId);
  const mine = computer.ownerId === myId || computer.ownerId === "";
  const Icon = computer.pc ? MonitorIcon : BoxIcon;

  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <Icon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{computer.name}</span>
        <span className="truncate text-xs text-muted-foreground">
          {computerDetails(computer, myId, ownerName)}
        </span>
        {mine ? <ComputerBots bots={bots} /> : null}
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
        onResize={canResize(computer) ? row.resize : null}
        onJoinAgain={canJoinAgain(computer) ? row.joinAgain : null}
        onDelete={canDelete(computer) ? row.remove : null}
      />
    </li>
  );
}
