import { RefreshCwIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { SettingsSection } from "~/features/settings/settings-section";
import { SpendingSection } from "~/features/usage/spending-section";
import { UsageCard } from "~/features/usage/usage-card";
import { useUsage } from "~/features/usage/use-usage";

export function UsagePage() {
  const page = useUsage();
  const usage = page.usage;

  return (
    <>
      <SettingsSection
        title="Usage"
        action={
          <Button size="sm" variant="outline" disabled={page.loading} onClick={page.refresh}>
            <RefreshCwIcon />
            Refresh
          </Button>
        }
      >
        <div className="px-3 sm:px-4">
          {usage === null && page.loading ? <LoadingState label="Reading usage" /> : null}
          {usage?.available ? <UsageCard usage={usage} /> : null}
          {usage !== null && !usage.available ? (
            <p role="alert" className="text-sm text-destructive-foreground">
              {usage.problem}
            </p>
          ) : null}
          {page.error ? (
            <p role="alert" className="text-sm text-destructive-foreground">
              {page.error}
            </p>
          ) : null}
        </div>
      </SettingsSection>
      {usage === null ? null : (
        <SettingsSection title="This billing month">
          <SpendingSection usage={usage} />
        </SettingsSection>
      )}
    </>
  );
}
