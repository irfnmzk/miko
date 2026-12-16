import type { Bot, Member } from "~/api/types";
import { memberName, possessive } from "~/features/members/member-names";

export function ownBots(bots: readonly Bot[], myId: string): Bot[] {
  return bots.filter((bot) => bot.ownerId === myId);
}

export function botOwnerLabel(bot: Bot, members: readonly Member[], myId: string): string | null {
  if (bot.ownerId === myId) return null;
  return possessive(memberName(members, bot.ownerId));
}
