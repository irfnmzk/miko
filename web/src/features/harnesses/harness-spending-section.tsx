import { SpendList } from "~/features/harnesses/kiro/spend-list";
import { formatSpend } from "~/features/harnesses/spend-format";
import { useHarnessSpending } from "~/features/harnesses/use-harness-spending";
import { SettingsSection } from "~/features/settings/settings-section";

export function HarnessSpendingSection({ harnessId, unit }: { harnessId: string; unit: string }) {
  const { spending, error } = useHarnessSpending(harnessId);
  if (error) {
    return (
      <p role="alert" className="text-sm text-destructive-foreground">
        {error}
      </p>
    );
  }
  if (spending === null) return null;
  const nothingYet = spending.bots.length === 0 && spending.people.length === 0;
  const format = (amount: number) => formatSpend(unit, amount);

  return (
    <SettingsSection title="This month">
      {nothingYet ? <p className="text-sm text-muted-foreground">No turns counted yet.</p> : null}
      {spending.people.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-subheading">People</h3>
          <SpendList label="Spending by person" spends={spending.people} format={format} />
        </div>
      ) : null}
      {spending.bots.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-subheading">By bot</h3>
          <SpendList label="Spending by bot" spends={spending.bots} format={format} />
        </div>
      ) : null}
    </SettingsSection>
  );
}
