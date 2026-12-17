import type { Spend } from "~/api/types";
import { SettingsGroup } from "~/features/settings/settings-section";
import { formatCredits, spendShare } from "~/features/harnesses/kiro/usage-text";

export function SpendList({
  label,
  spends,
  format = formatCredits,
}: {
  label: string;
  spends: Spend[];
  format?: (amount: number) => string;
}) {
  const largest = spends[0]?.credits ?? 0;
  return (
    <SettingsGroup label={label}>
      {spends.map((spend) => (
        <li key={spend.id} className="flex flex-col gap-1.5 px-4 py-2.5">
          <div className="flex items-baseline justify-between gap-3">
            <span className="min-w-0 truncate text-sm text-foreground">
              {spend.name || "Deleted"}
            </span>
            <span className="shrink-0 text-sm text-muted-foreground tabular-nums">
              {format(spend.credits)}
            </span>
          </div>
          <div className="h-1 overflow-hidden rounded-full bg-muted">
            <div
              className="h-full rounded-full bg-primary/70"
              style={{ width: spendShare(spend.credits, largest) }}
            />
          </div>
        </li>
      ))}
    </SettingsGroup>
  );
}
