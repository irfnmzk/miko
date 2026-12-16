import type { Bot } from "~/api/types";
import { Switch } from "~/components/ui/switch";
import { alwaysAllowDescription } from "~/features/vault/always-allow-description";
import { useAlwaysAllow } from "~/features/vault/use-always-allow";
import { useMyId } from "~/state/me-store";
import { useBotAlwaysAllow } from "~/state/vault-store";

export function BotAlwaysAllowOption({ bot }: { bot: Bot }) {
  const alwaysAllow = useBotAlwaysAllow(bot.id);
  const allowing = useAlwaysAllow();
  const myId = useMyId();
  if (bot.ownerId !== myId) return null;

  return (
    <label className="flex cursor-pointer items-center justify-between gap-3 rounded-md border border-border px-3 py-2.5">
      <span className="min-w-0">
        <span className="block text-sm font-medium text-foreground">Always allow secrets</span>
        <span className="mt-1 block text-xs leading-relaxed text-muted-foreground">
          {alwaysAllowDescription}
        </span>
        {allowing.error ? (
          <span role="alert" className="mt-1 block text-xs text-destructive-foreground">
            {allowing.error}
          </span>
        ) : null}
      </span>
      <Switch
        checked={alwaysAllow}
        onCheckedChange={(checked) => allowing.change(bot.id, checked)}
      />
    </label>
  );
}
