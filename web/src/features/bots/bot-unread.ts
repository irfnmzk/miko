import type { Bot } from "~/api/types";

export type SeenTimes = Readonly<Record<string, string>>;

function timeMs(value: string | undefined): number {
  if (value === undefined || value.length === 0) return Number.NEGATIVE_INFINITY;
  const parsed = Date.parse(value);
  return Number.isNaN(parsed) ? Number.NEGATIVE_INFINITY : parsed;
}

export function botIsUnread(bot: Bot, seen: SeenTimes, activeBotId: string | null): boolean {
  if (bot.id === activeBotId || bot.lastReplyAt.length === 0) return false;
  const seenAt = seen[bot.id];
  if (seenAt === undefined) return false;
  return timeMs(bot.lastReplyAt) > timeMs(seenAt);
}

export function withBaselines(seen: SeenTimes, bots: readonly Bot[]): SeenTimes {
  const unknown = bots.filter((bot) => seen[bot.id] === undefined);
  if (unknown.length === 0) return seen;
  const baselines = Object.fromEntries(unknown.map((bot) => [bot.id, bot.lastReplyAt]));
  return { ...seen, ...baselines };
}

export function withSeen(seen: SeenTimes, bot: Bot, now: Date): SeenTimes {
  const nowIso = now.toISOString();
  const seenAt = timeMs(bot.lastReplyAt) > now.getTime() ? bot.lastReplyAt : nowIso;
  if (timeMs(seen[bot.id]) >= timeMs(seenAt)) return seen;
  return { ...seen, [bot.id]: seenAt };
}
