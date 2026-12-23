import type { Bot } from "~/api/types";

export interface BotStatus {
  label: string;
  className: string;
}

export function botStatus(bot: Bot): BotStatus | null {
  if (bot.needsYou) return { label: "Needs you", className: "text-status-needs" };
  if (bot.running) return { label: "Working", className: "text-status-working" };
  return null;
}

export function botLine(bot: Bot): string {
  const waiting = bot.waiting[0];
  if (bot.needsYou && waiting) return waiting.text;
  if (bot.running && bot.workingIn) return bot.workingIn;
  return bot.lastReply || bot.label;
}

export function sortedBots(bots: Bot[]): Bot[] {
  return bots
    .filter((bot) => !bot.hidden)
    .toSorted((left, right) => {
      if (left.pinned !== right.pinned) return left.pinned ? -1 : 1;
      return (right.lastReplyAt || right.updatedAt).localeCompare(
        left.lastReplyAt || left.updatedAt,
      );
    });
}
