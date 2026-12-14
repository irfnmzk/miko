import type { Bot } from "~/api/types";
import { mascotColors, toMascot } from "~/features/bots/mascot-parts";

export const everyoneMentionColor = "var(--color-info, #5aa8ff)";

export function mentionColor(bot: Bot | null): string {
  if (bot === null) return everyoneMentionColor;
  return mascotColors[toMascot(bot.picture).color];
}
