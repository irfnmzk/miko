import { PlusIcon, RefreshCwIcon } from "lucide-react";
import { useState } from "react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { AccountRow } from "~/features/harnesses/kiro/account-row";
import { AddAccountDialog } from "~/features/harnesses/kiro/add-account-dialog";
import { HostLoginRow } from "~/features/harnesses/kiro/host-login-row";
import { KiroSetupSection } from "~/features/harnesses/kiro/kiro-setup-section";
import { SpendingSection } from "~/features/harnesses/kiro/spending-section";
import { leftLine } from "~/features/harnesses/kiro/usage-text";
import { useUsage } from "~/features/harnesses/kiro/use-usage";

export function KiroPage() {
  const page = useUsage();
  const usage = page.usage;
  const [adding, setAdding] = useState(false);

  return (
    <>
      <KiroSetupSection />
      <SettingsSection
        title={usage?.agent ?? "Kiro"}
        action={
          <div className="flex gap-2">
            <Button size="sm" variant="outline" disabled={page.loading} onClick={page.refresh}>
              <RefreshCwIcon />
              Refresh
            </Button>
            <Button size="sm" variant="outline" onClick={() => setAdding(true)}>
              <PlusIcon />
              Add
            </Button>
          </div>
        }
      >
        {usage === null && page.loading ? <LoadingState label="Reading usage" /> : null}
        {usage?.available ? (
          <p className="text-sm text-muted-foreground tabular-nums">{leftLine(usage)}</p>
        ) : null}
        {usage === null ? null : (
          <SettingsGroup label="Accounts">
            {usage.accounts.length === 0 ? <HostLoginRow usage={usage} /> : null}
            {usage.accounts.map((account) => (
              <AccountRow key={account.id} account={account} onChanged={page.reload} />
            ))}
          </SettingsGroup>
        )}
        {page.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {page.error}
          </p>
        ) : null}
      </SettingsSection>
      {usage === null ? null : (
        <SettingsSection title="This month">
          <SpendingSection usage={usage} />
        </SettingsSection>
      )}
      {usage === null ? null : (
        <AddAccountDialog
          agent={usage.agent}
          open={adding}
          onClose={() => setAdding(false)}
          onAdded={() => {
            setAdding(false);
            page.reload();
          }}
        />
      )}
    </>
  );
}
