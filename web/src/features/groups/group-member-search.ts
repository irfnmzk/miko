import type { Bot } from "~/api/types";

export function botMatchesSearch(bot: Bot, query: string): boolean {
  const wanted = query.trim().toLowerCase();
  if (wanted === "") return true;
  return bot.name.toLowerCase().includes(wanted) || bot.label.toLowerCase().includes(wanted);
}
