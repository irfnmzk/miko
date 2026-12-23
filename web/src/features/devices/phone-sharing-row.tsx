import { SmartphoneIcon } from "lucide-react";

import type { Sharing, SharingNetwork } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Switch } from "~/components/ui/switch";
import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import {
  networkReady,
  phoneSharingHelp,
  phoneSharingText,
  sharingNetworks,
} from "~/features/devices/phone-sharing-text";

export function PhoneSharingRow({
  sharing,
  busy,
  error,
  onCheck,
  onTurn,
  onChoose,
}: {
  sharing: Sharing | null;
  busy: boolean;
  error: string;
  onCheck: () => void;
  onTurn: (on: boolean) => void;
  onChoose: (network: SharingNetwork) => void;
}) {
  const help = phoneSharingHelp(sharing);
  const ready = networkReady(sharing);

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
      {sharing ? (
        <div className="flex min-w-0 flex-wrap items-center justify-between gap-2 ps-8">
          <span className="text-label text-muted-foreground">Connect over</span>
          <ToggleGroup
            aria-label="Connect over"
            value={[sharing.network]}
            disabled={busy}
            onValueChange={(value: unknown[]) => {
              const chosen = sharingNetworks.find((choice) => choice.network === value[0]);
              if (chosen) onChoose(chosen.network);
            }}
          >
            {sharingNetworks.map((choice) => (
              <ToggleGroupItem key={choice.network} value={choice.network}>
                {choice.label}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </div>
      ) : null}
      {error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {error}
        </p>
      ) : null}
    </li>
  );
}
