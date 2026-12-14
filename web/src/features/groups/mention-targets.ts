import type { Bot } from "~/api/types";
import type { MentionTarget } from "~/features/composer/composer-command-items";

const descriptionLength = 80;

function firstLine(text: string): string {
  const line = text.trim().split("\n")[0]?.trim() ?? "";
  return line.length > descriptionLength ? `${line.slice(0, descriptionLength - 1)}…` : line;
}

export function mentionTargetsOf(members: Bot[]): MentionTarget[] {
  return members.map((bot) => ({
    botId: bot.id,
    name: bot.name,
    description: firstLine(bot.job.text),
  }));
}
