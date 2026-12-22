import type { Bot } from "~/api/types";

export function canUseBotSessionOptions(bot: Bot | undefined, memberId: string): boolean {
  return bot === undefined || bot.ownerId === memberId;
}
