import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { activityText, agoText, approvalText } from "~/features/vault/vault-text";
import { useBotNames } from "~/features/connections/use-bot-names";
import { useNow } from "~/lib/use-now";
import { useVaultStore } from "~/state/vault-store";

export function VaultActivity() {
  const activity = useVaultStore((state) => state.vault.activity);
  const names = useBotNames();
  const now = useNow(60_000);
  if (activity.length === 0) return null;

  return (
    <SettingsSection title="Activity">
      <SettingsGroup label="Activity">
        {activity.map((use) => (
          <li key={use.id} className="flex min-w-0 items-center gap-3 px-4 py-2.5">
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="text-sm text-foreground sm:truncate">
                {activityText(use, names)}
              </span>
              <span className="text-xs text-muted-foreground sm:hidden">
                {approvalText(use)} · {agoText(use.createdAt, now)}
              </span>
            </span>
            <span className="shrink-0 text-xs text-muted-foreground max-sm:hidden">
              {approvalText(use)}
            </span>
            <span className="w-20 shrink-0 text-right text-xs text-muted-foreground max-sm:hidden">
              {agoText(use.createdAt, now)}
            </span>
          </li>
        ))}
      </SettingsGroup>
    </SettingsSection>
  );
}
