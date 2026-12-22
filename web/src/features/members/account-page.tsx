import { LoadingState } from "~/components/ui/loading-state";
import { SpendMeterRow } from "~/features/members/spend-meter-row";
import { resetText } from "~/features/members/limits-text";
import { NameFieldRow } from "~/features/members/name-field-row";
import { useAccount } from "~/features/members/use-account";
import { ValueRow } from "~/features/members/value-row";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";

export function AccountPage() {
  const account = useAccount();
  const me = account.me;
  if (me === null) return <LoadingState label="Reading your account" />;

  return (
    <>
      <SettingsSection title="Account">
        <SettingsGroup label="Account">
          <NameFieldRow label="Your name" value={me.name} onSave={account.rename} />
        </SettingsGroup>
        {account.error ? (
          <p role="alert" className="text-sm text-destructive-foreground">
            {account.error}
          </p>
        ) : null}
      </SettingsSection>
      <SettingsSection title="This month">
        <SettingsGroup label="Usage this month">
          {account.lines.map((line) =>
            line.spendLeft !== null ? (
              <SpendMeterRow
                key={line.label}
                label={line.label}
                value={line.value}
                percent={line.spendLeft.percent}
                left={line.spendLeft.text}
              />
            ) : (
              <ValueRow key={line.label} label={line.label} value={line.value} />
            ),
          )}
        </SettingsGroup>
        <p className="text-sm text-muted-foreground">{resetText(me.limits.spendResets)}</p>
      </SettingsSection>
    </>
  );
}
