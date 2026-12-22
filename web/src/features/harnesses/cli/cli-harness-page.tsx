import { RefreshCwIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import type { CLIHarness } from "~/features/harnesses/cli/cli-harnesses";
import { CLILimitRow } from "~/features/harnesses/cli/cli-limit-row";
import { CLISetupSection } from "~/features/harnesses/cli/cli-setup-section";
import { accountLine } from "~/features/harnesses/cli/limit-text";
import { useCLIStatus } from "~/features/harnesses/cli/use-cli-status";
import { HarnessSpendingSection } from "~/features/harnesses/harness-spending-section";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function CLIHarnessPage({ harness }: { harness: CLIHarness }) {
  const page = useCLIStatus(harness.id, harness.name);
  const status = page.status;
  if (status === null) {
    return page.error ? (
      <p role="alert" className="text-sm text-destructive-foreground">
        {page.error}
      </p>
    ) : (
      <LoadingState label={`Checking ${harness.name}`} />
    );
  }
  if (!status.installed || !status.signedIn) {
    return (
      <CLISetupSection
        harness={harness}
        status={status}
        checking={page.checking}
        onCheckAgain={page.checkAgain}
      />
    );
  }

  return (
    <>
      <SettingsSection
        title={harness.name}
        action={
          <Button size="sm" variant="outline" disabled={page.checking} onClick={page.checkAgain}>
            <RefreshCwIcon />
            Refresh
          </Button>
        }
      >
        <p className="text-sm text-muted-foreground">{accountLine(status.account, status.plan)}</p>
        {status.limits.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Your plan's limits show here after a bot's first turn.
          </p>
        ) : (
          <SettingsGroup label="Plan limits">
            {status.limits.map((limit) => (
              <CLILimitRow key={`${limit.kind}-${limit.name}`} limit={limit} />
            ))}
          </SettingsGroup>
        )}
      </SettingsSection>
      <HarnessSpendingSection harnessId={harness.id} unit={harness.costUnit} />
      <p className="text-xs text-muted-foreground">{harness.spendNote}</p>
    </>
  );
}
