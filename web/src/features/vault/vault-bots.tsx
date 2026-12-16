import { Switch } from "~/components/ui/switch";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { useOwnBots } from "~/features/members/use-own-bots";
import { SettingsGroup, SettingsSection } from "~/features/settings/settings-section";
import { alwaysAllowDescription } from "~/features/vault/always-allow-description";
import { useAlwaysAllow } from "~/features/vault/use-always-allow";
import { useVaultStore } from "~/state/vault-store";

export function VaultBots() {
  const bots = useOwnBots();
  const access = useVaultStore((state) => state.vault.bots);
  const allowing = useAlwaysAllow();
  if (bots.length === 0) return null;
  const allowed = new Set(access.filter((each) => each.alwaysAllow).map((each) => each.botId));

  return (
    <SettingsSection title="Bots">
      <p className="text-xs text-muted-foreground">{alwaysAllowDescription}</p>
      <SettingsGroup label="Bots">
        {bots.map((bot) => (
          <li key={bot.id} className="flex items-center gap-3 px-4 py-2.5">
            <BotAvatar bot={bot} className="size-6" />
            <span className="min-w-0 flex-1 truncate text-sm">{bot.name}</span>
            <span className="shrink-0 text-xs text-muted-foreground">Always allow</span>
            <Switch
              aria-label={`${bot.name} always allowed`}
              checked={allowed.has(bot.id)}
              onCheckedChange={(checked) => allowing.change(bot.id, checked)}
            />
          </li>
        ))}
      </SettingsGroup>
      {allowing.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {allowing.error}
        </p>
      ) : null}
    </SettingsSection>
  );
}
