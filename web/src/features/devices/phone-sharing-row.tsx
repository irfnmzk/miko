import { SmartphoneIcon } from "lucide-react";

import type { Sharing } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Switch } from "~/components/ui/switch";
import { phoneSharingHelp, phoneSharingText } from "~/features/devices/phone-sharing-text";

export function PhoneSharingRow({
  sharing,
  busy,
  error,
  onCheck,
  onTurn,
}: {
  sharing: Sharing | null;
  busy: boolean;
  error: string;
  onCheck: () => void;
  onTurn: (on: boolean) => void;
}) {
  const help = phoneSharingHelp(sharing);
  const ready = sharing?.tailscale === "ready";

  return (
    <li className="flex min-w-0 flex-col gap-3 px-4 py-3">
      <div className="flex min-w-0 items-center gap-3">
        <SmartphoneIcon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium text-foreground">Phone access</span>
          <span className="text-xs text-muted-foreground">{phoneSharingText(sharing)}</span>
        </span>
        {ready ? (
          <Switch
            aria-label="Phone access"
            checked={sharing.on}
            disabled={busy}
            onCheckedChange={onTurn}
          />
        ) : (
          <div className="flex shrink-0 gap-2">
            {help ? (
              <Button
                size="sm"
                variant="outline"
                render={<a href={help.href} target="_blank" rel="noreferrer" />}
              >
                {help.label}
              </Button>
            ) : null}
            <Button size="sm" variant="ghost" disabled={busy} onClick={onCheck}>
              Check again
            </Button>
          </div>
        )}
      </div>
      {error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {error}
        </p>
      ) : null}
    </li>
  );
}
