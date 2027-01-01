import type { Member } from "~/api/types";

export function displayedMemberName(member: Member): string {
  return member.name || "Someone";
}

export function filterMembers(members: Member[], query: string): Member[] {
  const normalizedQuery = query.trim().toLowerCase();
  if (normalizedQuery === "") return members;
  return members.filter((member) =>
    displayedMemberName(member).toLowerCase().includes(normalizedQuery),
  );
}
