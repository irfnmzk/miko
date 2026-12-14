import type { Bot, Group } from "~/api/types";

export function memberStatus(bot: Bot, group: Group, groups: Group[]): string {
  if (!bot.running) return "Idle";
  if (bot.workingIn === group.id) return "Working here";
  const elsewhere = groups.find((candidate) => candidate.id === bot.workingIn);
  if (elsewhere) return `Busy in ${elsewhere.name}`;
  return "Busy in its own chat";
}
