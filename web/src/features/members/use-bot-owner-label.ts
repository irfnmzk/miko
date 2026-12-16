import type { Bot } from "~/api/types";
import { botOwnerLabel } from "~/features/members/own-bots";
import { useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";

export function useBotOwnerLabel(bot: Bot | null): string | null {
  const myId = useMyId();
  return useMembersStore((state) =>
    bot === null ? null : botOwnerLabel(bot, state.members, myId),
  );
}
