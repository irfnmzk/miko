import type { Bot } from "~/api/types";
import { mascotColors, mascotTileColors, toMascot } from "~/features/bots/mascot-parts";

export const everyoneMentionColor = "var(--color-info, #5aa8ff)";

export function mentionColor(bot: Bot | null): string {
  if (bot === null) return everyoneMentionColor;
  const color = toMascot(bot.picture).color;
  return `light-dark(${mascotTileColors[color]}, ${mascotColors[color]})`;
}
