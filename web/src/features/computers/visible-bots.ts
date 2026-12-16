import type { Bot } from "~/api/types";

export const collapsedBotCount = 5;

export interface VisibleBots {
  shown: Bot[];
  hidden: number;
}

export function visibleBots(bots: Bot[], expanded: boolean): VisibleBots {
  if (expanded || bots.length <= collapsedBotCount) return { shown: bots, hidden: 0 };
  return { shown: bots.slice(0, collapsedBotCount), hidden: bots.length - collapsedBotCount };
}
