import { Switch } from "~/components/ui/switch";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { SettingsGroup } from "~/features/settings/settings-section";
import { useBotsStore } from "~/state/bots-store";

export function ConnectionBots({
  grantedBotIds,
  onChange,
}: {
  grantedBotIds: string[];
  onChange: (botId: string, granted: boolean) => void;
}) {
  const bots = useBotsStore((state) => state.bots);
  const granted = new Set(grantedBotIds);

  return (
    <SettingsGroup label="Bots">
      {bots.map((bot) => (
        <li key={bot.id} className="flex items-center gap-3 px-4 py-2.5">
          <BotAvatar bot={bot} className="size-6" />
          <span className="min-w-0 flex-1 truncate text-sm">{bot.name}</span>
          <Switch
            aria-label={`${bot.name} can use it`}
            checked={granted.has(bot.id)}
            onCheckedChange={(checked) => onChange(bot.id, checked)}
          />
        </li>
      ))}
    </SettingsGroup>
  );
}
