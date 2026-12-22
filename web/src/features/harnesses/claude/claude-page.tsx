import { RefreshCwIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { LoadingState } from "~/components/ui/loading-state";
import { ClaudeLimitRow } from "~/features/harnesses/claude/claude-limit-row";
import { ClaudeSetupSection } from "~/features/harnesses/claude/claude-setup-section";
import { accountLine } from "~/features/harnesses/claude/limit-text";
import { useClaudeStatus } from "~/features/harnesses/claude/use-claude-status";
import { DollarSpendingSection } from "~/features/harnesses/miko/dollar-spending-section";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function ClaudePage() {
  const page = useClaudeStatus();
  const status = page.status;
  if (status === null) {
    return page.error ? (
      <p role="alert" className="text-sm text-destructive-foreground">
        {page.error}
      </p>
    ) : (
      <LoadingState label="Checking Claude Code" />
    );
  }
  if (!status.installed || !status.signedIn) {
    return (
      <ClaudeSetupSection status={status} checking={page.checking} onCheckAgain={page.checkAgain} />
    );
  }

  return (
    <>
      <SettingsSection
        title="Claude Code"
        action={
          <Button size="sm" variant="outline" disabled={page.checking} onClick={page.checkAgain}>
            <RefreshCwIcon />
            Refresh
          </Button>
        }
      >
        <p className="text-sm text-muted-foreground">{accountLine(status.account)}</p>
        {status.limits.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Your plan's limits show here after a bot's first turn.
          </p>
        ) : (
          <SettingsGroup label="Plan limits">
            {status.limits.map((limit) => (
              <ClaudeLimitRow key={limit.kind} limit={limit} />
            ))}
          </SettingsGroup>
        )}
      </SettingsSection>
      <DollarSpendingSection harnessId="claude" />
      <p className="text-xs text-muted-foreground">
        Dollars are Claude Code's own count at API prices. Your plan is billed at its flat price.
      </p>
    </>
  );
}
