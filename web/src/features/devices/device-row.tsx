import { LaptopIcon, LogOutIcon, Trash2Icon } from "lucide-react";

import type { AuthSession } from "~/api/types";
import { Button } from "~/components/ui/button";
import { lastSeenText } from "~/features/devices/device-text";

export function DeviceRow({
  session,
  readAt,
  busy,
  onRevoke,
}: {
  session: AuthSession;
  readAt: number;
  busy: boolean;
  onRevoke: () => void;
}) {
  const RevokeIcon = session.current ? LogOutIcon : Trash2Icon;

  return (
    <li className="flex min-w-0 items-center gap-3 px-4 py-3">
      <LaptopIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{session.name}</span>
        <span className="truncate text-xs text-muted-foreground">
          {session.current ? "This device" : lastSeenText(session.lastSeenAt, readAt)}
        </span>
      </span>
      <Button
        size="icon-sm"
        variant="ghost"
        aria-label={session.current ? "Sign out" : `Sign out ${session.name}`}
        disabled={busy}
        onClick={onRevoke}
      >
        <RevokeIcon />
      </Button>
    </li>
  );
}
