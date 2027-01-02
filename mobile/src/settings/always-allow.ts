import type { Bot, BotSecretAccess } from "~/api/types";

export function alwaysAllowedBotIds(access: BotSecretAccess[]): string[] {
  return access.filter((bot) => bot.alwaysAllow).map((bot) => bot.botId);
}

export function sameBotSelection(first: string[], second: string[]): boolean {
  return first.length === second.length && first.every((botId) => second.includes(botId));
}

export function botName(botId: string, bots: Bot[]): string {
  return bots.find((bot) => bot.id === botId)?.name ?? botId;
}

export function alwaysAllowSummary(access: BotSecretAccess[], bots: Bot[]): string {
  const selected = alwaysAllowedBotIds(access).map((botId) => botName(botId, bots));
  if (selected.length === 0) return "No bots can use your secrets without asking.";
  if (selected.length === 1) return `${selected[0]} can use your secrets without asking.`;
  return `${selected.length} bots can use your secrets without asking.`;
}

export function filterEligibleBots(
  access: BotSecretAccess[],
  bots: Bot[],
  query: string,
): string[] {
  const normalized = query.trim().toLocaleLowerCase();
  if (normalized === "") return access.map((bot) => bot.botId);
  return access
    .map((bot) => bot.botId)
    .filter((botId) => botName(botId, bots).toLocaleLowerCase().includes(normalized));
}
