import type { Bot, Member } from "~/api/types";
import { botMatchesSearch } from "~/features/groups/group-member-search";
import { maximumGroupBots } from "~/features/groups/member-selection";

export type Recipient =
  | { kind: "bot"; id: string; name: string; bot: Bot }
  | { kind: "person"; id: string; name: string; member: Member };

export function botRecipient(bot: Bot): Recipient {
  return { kind: "bot", id: bot.id, name: bot.name, bot };
}

export function personRecipient(member: Member): Recipient {
  return { kind: "person", id: member.id, name: member.name, member };
}

export function recipientMatchesSearch(recipient: Recipient, query: string): boolean {
  if (recipient.kind === "bot") return botMatchesSearch(recipient.bot, query);
  return recipient.name.toLowerCase().includes(query.trim().toLowerCase());
}

export function recipientIds(recipients: Recipient[]): { botIds: string[]; peopleIds: string[] } {
  return {
    botIds: recipients.filter((each) => each.kind === "bot").map((each) => each.id),
    peopleIds: recipients.filter((each) => each.kind === "person").map((each) => each.id),
  };
}

export function withinBotLimit(recipients: Recipient[]): Recipient[] {
  let bots = 0;
  return recipients.filter((each) => {
    if (each.kind !== "bot") return true;
    bots += 1;
    return bots <= maximumGroupBots;
  });
}
