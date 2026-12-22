import type { Member } from "~/api/types";
import {
  type SpendHarness,
  roleText,
  spendText,
  storageText,
} from "~/features/members/limits-text";
import { unknownPersonName } from "~/features/members/member-names";
import { formatBytes } from "~/lib/byte-size";

export function memberTitle(member: Member): string {
  const name = member.name === "" ? unknownPersonName : member.name;
  return member.me ? `${name} (you)` : name;
}

export function memberUsageText(member: Member, harnesses: SpendHarness[]): string {
  const role = roleText(member.role);
  const usage = member.usage;
  const limits = member.limits;
  if (usage === undefined || limits === undefined) return role;
  const spends = harnesses
    .filter((harness) => (usage.spent[harness.id] ?? 0) > 0 || (limits.spend[harness.id] ?? 0) > 0)
    .map((harness) => `${harness.name} ${spendText(harness, usage, limits)}`);
  const month =
    spends.length === 0 ? "Nothing spent this month" : `${spends.join(" · ")} this month`;
  const storage = limits.unlimited
    ? `${formatBytes(usage.storageBytes)} stored`
    : `${storageText(usage.storageBytes, limits.storageMb, false)} stored`;
  return `${role} · ${month} · ${storage}`;
}
