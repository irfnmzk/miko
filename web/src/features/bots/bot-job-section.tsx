import type { Bot } from "~/api/types";
import { BotField } from "~/features/bots/bot-field";

export function BotJobSection({ bot }: { bot: Bot }) {
  return (
    <BotField label="Job">
      <p
        className="rounded-md border border-border px-3 py-2 text-sm whitespace-pre-wrap text-foreground select-text"
        dir="auto"
      >
        {bot.job.text || (
          <span className="text-muted-foreground">
            Not set yet. Tell the bot in chat what it should do.
          </span>
        )}
      </p>
    </BotField>
  );
}
