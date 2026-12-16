import type { Bot } from "~/api/types";
import { homeStorageText } from "~/features/bots/home-backup-text";

export function BotStorageRow({ bot }: { bot: Bot }) {
  return (
    <div className="rounded-md border border-border px-3 py-2.5">
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm font-medium text-foreground">Storage</span>
        <span className="text-sm text-muted-foreground tabular-nums">
          {homeStorageText(bot.save)}
        </span>
      </div>
      {bot.save.error ? (
        <p role="alert" className="mt-1 text-xs text-destructive-foreground">
          {bot.save.error}
        </p>
      ) : null}
    </div>
  );
}
