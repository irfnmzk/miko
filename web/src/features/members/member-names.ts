import type { Member } from "~/api/types";

export const unknownPersonName = "Someone";

export function memberName(members: readonly Member[], memberId: string): string {
  const name = members.find((member) => member.id === memberId)?.name ?? "";
  return name === "" ? unknownPersonName : name;
}

export function possessive(name: string): string {
  return name.endsWith("s") ? `${name}'` : `${name}'s`;
}

export function senderLabel(
  members: readonly Member[],
  memberId: string | undefined,
  myId: string,
): string | null {
  if (memberId === undefined || memberId === "" || memberId === myId) return null;
  return memberName(members, memberId);
}

export function otherMembers(members: readonly Member[], myId: string): Member[] {
  return members.filter((member) => member.id !== myId);
}

export function personInitial(name: string): string {
  return name.trim().charAt(0).toUpperCase() || "?";
}
