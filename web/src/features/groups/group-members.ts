import type { Bot, Group } from "~/api/types";

export function membersOf(group: Group, bots: Bot[]): Bot[] {
  return group.botIds
    .map((botId) => bots.find((bot) => bot.id === botId))
    .filter((bot): bot is Bot => bot !== undefined);
}

export function isWorkingHere(bot: Bot, group: Group): boolean {
  return bot.running && bot.workingIn === group.id;
}

export function groupIsBusy(group: Group, bots: Bot[]): boolean {
  return membersOf(group, bots).some((bot) => isWorkingHere(bot, group));
}

export function matchesQuery(group: Group, query: string): boolean {
  const wanted = query.trim().toLowerCase();
  return wanted === "" || group.name.toLowerCase().includes(wanted);
}

export interface GroupActivityLine {
  bot: Bot;
  state: "working" | "waiting";
}

export function groupActivity(group: Group, members: Bot[]): GroupActivityLine[] {
  const lines: GroupActivityLine[] = [];
  for (const bot of members) {
    if (isWorkingHere(bot, group)) lines.push({ bot, state: "working" });
    else if (group.waitingBotIds.includes(bot.id)) lines.push({ bot, state: "waiting" });
  }
  return lines;
}
