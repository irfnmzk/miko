import { BoxIcon, MonitorIcon } from "lucide-react";

import type { Bot, Computer } from "~/api/types";
import { ComputerBots } from "~/features/computers/computer-bots";
import { ComputerOwner } from "~/features/computers/computer-owner";
import { ComputerRowMenu } from "~/features/computers/computer-row-menu";
import { ComputerStatus } from "~/features/computers/computer-status";
import {
  canDelete,
  canJoinAgain,
  canResize,
  computerDetails,
  isMine,
  needsImageUpdate,
} from "~/features/computers/computer-text";
import { useComputerRow } from "~/features/computers/use-computer-row";
import { useMemberName } from "~/features/members/use-member-name";
import { useMyId } from "~/state/me-store";

export function ComputerRow({
  computer,
  bots,
  showOwner,
}: {
  computer: Computer;
  bots: Bot[];
  showOwner: boolean;
}) {
  const row = useComputerRow(computer.id, computer.name);
  const myId = useMyId();
  const ownerName = useMemberName(computer.ownerId);
  const mine = isMine(computer, myId);
  const Icon = computer.pc ? MonitorIcon : BoxIcon;

  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <Icon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="flex min-w-0 items-center gap-3">
          <span className="truncate text-sm font-medium text-foreground">{computer.name}</span>
          {showOwner ? <ComputerOwner name={ownerName} mine={mine} /> : null}
        </span>
        <span className="truncate text-xs text-muted-foreground">
          {computerDetails(computer, myId)}
        </span>
        {mine ? <ComputerBots bots={bots} /> : null}
        {row.error || computer.problem ? (
          <span role="alert" className="truncate text-xs text-destructive-foreground">
            {row.error ?? computer.problem}
          </span>
        ) : null}
      </span>
      <ComputerStatus computer={computer} busy={row.busy} onUpdate={row.updateImage} />
      <ComputerRowMenu
        name={computer.name}
        busy={row.busy}
        onRename={computer.pc && mine ? row.rename : null}
        onResize={canResize(computer) ? row.resize : null}
        onJoinAgain={canJoinAgain(computer) ? row.joinAgain : null}
        onUpdateImage={needsImageUpdate(computer) ? row.updateImage : null}
        onDelete={canDelete(computer) ? row.remove : null}
      />
    </li>
  );
}
