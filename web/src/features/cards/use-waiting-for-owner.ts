import { waitingForOwnerText } from "~/features/cards/card-owner";
import { useBotsStore } from "~/state/bots-store";
import { useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";

export function useWaitingForOwner(botId: string): string | null {
  const ownerId = useBotsStore((state) => state.bots.find((bot) => bot.id === botId)?.ownerId);
  const myId = useMyId();
  return useMembersStore((state) => waitingForOwnerText(ownerId ?? "", myId, state.members));
}
