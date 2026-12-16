import type { Member } from "~/api/types";
import { memberName } from "~/features/members/member-names";

export function waitingForOwnerText(
  ownerId: string,
  myId: string,
  members: readonly Member[],
): string | null {
  if (ownerId === "" || ownerId === myId) return null;
  return `Waiting for ${memberName(members, ownerId)}.`;
}
