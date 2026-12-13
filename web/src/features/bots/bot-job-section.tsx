import type { Bot } from "~/api/types";
import { DetailsSection } from "~/features/bots/details-section";

export function BotJobSection({ bot }: { bot: Bot }) {
  return (
    <DetailsSection title="Job">
      <p className="text-sm whitespace-pre-wrap text-foreground select-text" dir="auto">
        {bot.job.text || "Not set yet. Tell the bot in chat what it should do."}
      </p>
    </DetailsSection>
  );
}
