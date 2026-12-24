import type { Bot } from "~/api/types";

function matchesQuery(bot: Bot, query: string): boolean {
  const normalizedQuery = query.trim().toLowerCase();
  if (normalizedQuery.length === 0) return true;
  return bot.name.toLowerCase().includes(normalizedQuery);
}

function newestFirst(left: Bot, right: Bot): number {
  return Date.parse(right.createdAt) - Date.parse(left.createdAt);
}

function pinnedFirst(left: Bot, right: Bot): number {
  if (left.pinned === right.pinned) return newestFirst(left, right);
  return left.pinned ? -1 : 1;
}

export function sidebarBots(bots: readonly Bot[], query: string): Bot[] {
  return bots.filter((bot) => !bot.hidden && matchesQuery(bot, query)).toSorted(pinnedFirst);
}

export function hiddenBots(bots: readonly Bot[], query: string): Bot[] {
  return bots.filter((bot) => bot.hidden && matchesQuery(bot, query)).toSorted(newestFirst);
}

function inSavedOrder(left: Bot, right: Bot): number {
  if (left.pinned !== right.pinned) return left.pinned ? -1 : 1;
  const byPosition = left.position - right.position;
  return byPosition === 0 ? newestFirst(left, right) : byPosition;
}

export function firstBot(bots: readonly Bot[]): Bot | null {
  return bots.filter((bot) => !bot.hidden).toSorted(inSavedOrder)[0] ?? null;
}
