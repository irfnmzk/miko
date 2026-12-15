import { ChevronRightIcon } from "lucide-react";

import type { Connection } from "~/api/types";
import { ConnectionIcon } from "~/features/connections/connection-icon";
import { ConnectionStatusLabel } from "~/features/connections/connection-status-label";

export function ConnectionRow({
  connection,
  bots,
  onOpen,
}: {
  connection: Connection;
  bots: string;
  onOpen: () => void;
}) {
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className="flex w-full min-w-0 cursor-pointer items-center gap-3 px-4 py-3 text-left outline-none hover:bg-accent focus-visible:bg-accent"
      >
        <ConnectionIcon icon={connection.icon} className="size-6" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium text-foreground">{connection.title}</span>
          <span className="truncate text-xs text-muted-foreground">
            {bots || connection.domain}
          </span>
        </span>
        <ConnectionStatusLabel connection={connection} />
        <ChevronRightIcon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
      </button>
    </li>
  );
}
