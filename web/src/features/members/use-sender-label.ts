import { senderLabel } from "~/features/members/member-names";
import { useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";

export function useSenderLabel(memberId: string | undefined): string | null {
  const myId = useMyId();
  return useMembersStore((state) => senderLabel(state.members, memberId, myId));
}
