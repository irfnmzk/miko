import type { Member } from "~/api/types";
import { creditsText, roleText, storageText } from "~/features/members/limits-text";
import { unknownPersonName } from "~/features/members/member-names";
import { formatBytes } from "~/lib/byte-size";

export function memberTitle(member: Member): string {
  const name = member.name === "" ? unknownPersonName : member.name;
  return member.me ? `${name} (you)` : name;
}

export function memberUsageText(member: Member): string {
  const role = roleText(member.role);
  const usage = member.usage;
  const limits = member.limits;
  if (usage === undefined || limits === undefined) return role;
  const credits = `${creditsText(usage, limits)} credits this month`;
  const storage = limits.unlimited
    ? `${formatBytes(usage.storageBytes)} stored`
    : `${storageText(usage.storageBytes, limits.storageMb, false)} stored`;
  return `${role} · ${credits} · ${storage}`;
}
