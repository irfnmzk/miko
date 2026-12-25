import type { Bot } from "~/api/types";

export function botLine(bot: Bot): string {
  const waiting = bot.waiting[0];
  if (bot.needsYou && waiting) return waiting.text;
  if (bot.running && bot.workingIn) return bot.workingIn;
  return bot.lastReply || bot.label;
}
