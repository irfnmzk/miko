import type { Member } from "~/api/types";
import { creditsText, roleText } from "~/features/members/limits-text";
import { unknownPersonName } from "~/features/members/member-names";

export function memberTitle(member: Member): string {
  const name = member.name === "" ? unknownPersonName : member.name;
  return member.me ? `${name} (you)` : name;
}

export function memberCreditsText(member: Member): string {
  const role = roleText(member.role);
  if (member.usage === undefined || member.limits === undefined) return role;
  return `${role} · ${creditsText(member.usage, member.limits)} credits this month`;
}
