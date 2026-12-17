import { SpendList } from "~/features/harnesses/kiro/spend-list";
import { formatDollars } from "~/features/harnesses/miko/model-filter";
import { useDollarSpending } from "~/features/harnesses/miko/use-dollar-spending";
import { SettingsSection } from "~/features/settings/settings-section";

export function DollarSpendingSection() {
  const { spending, error } = useDollarSpending();
  if (error) {
    return (
      <p role="alert" className="text-sm text-destructive-foreground">
        {error}
      </p>
    );
  }
  if (spending === null) return null;
  const nothingYet =
    spending.bots.length === 0 && spending.groups.length === 0 && spending.people.length === 0;

  return (
    <SettingsSection title="This month">
      {nothingYet ? <p className="text-sm text-muted-foreground">No turns counted yet.</p> : null}
      {spending.people.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-subheading">People</h3>
          <SpendList label="Spending by person" spends={spending.people} format={formatDollars} />
        </div>
      ) : null}
      {spending.bots.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-subheading">By bot</h3>
          <SpendList label="Spending by bot" spends={spending.bots} format={formatDollars} />
        </div>
      ) : null}
      {spending.groups.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-subheading">By group chat</h3>
          <SpendList
            label="Spending by group chat"
            spends={spending.groups}
            format={formatDollars}
          />
        </div>
      ) : null}
    </SettingsSection>
  );
}
