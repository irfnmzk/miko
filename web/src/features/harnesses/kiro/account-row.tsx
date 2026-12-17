import { Trash2Icon } from "lucide-react";

import type { AgentAccount } from "~/api/types";
import { Button } from "~/components/ui/button";
import { Switch } from "~/components/ui/switch";
import { accountNote } from "~/features/harnesses/kiro/account-text";
import { CreditsBar } from "~/features/harnesses/kiro/credits-bar";
import { usedOfIncluded } from "~/features/harnesses/kiro/usage-text";
import { useAccountRow } from "~/features/harnesses/kiro/use-account-row";

export function AccountRow({
  account,
  onChanged,
}: {
  account: AgentAccount;
  onChanged: () => void;
}) {
  const row = useAccountRow(account.id, onChanged);
  const note = accountNote(account);

  return (
    <li className="flex flex-col gap-2 px-4 py-3">
      <div className="flex min-w-0 items-center gap-3">
        <span className="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
          {account.label}
        </span>
        {note ? <span className="shrink-0 text-xs text-warning-foreground">{note}</span> : null}
        <Switch
          checked={!account.reserved}
          disabled={row.busy}
          aria-label={`Let bots use ${account.label}`}
          onCheckedChange={row.setInUse}
        />
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label={`Remove ${account.label}`}
          disabled={row.busy}
          onClick={row.remove}
        >
          <Trash2Icon />
        </Button>
      </div>
      <div className="flex items-center gap-3">
        <CreditsBar label={`Credits used on ${account.label}`} percent={account.percent} />
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          {usedOfIncluded(account.used, account.included)}
        </span>
      </div>
      {row.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {row.error}
        </p>
      ) : null}
    </li>
  );
}
