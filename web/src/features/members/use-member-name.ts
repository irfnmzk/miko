import { memberName } from "~/features/members/member-names";
import { useMembersStore } from "~/state/members-store";

export function useMemberName(memberId: string): string {
  return useMembersStore((state) => memberName(state.members, memberId));
}
