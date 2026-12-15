import type { Item } from "~/api/types";
import { pendingTakeoverOf, type TakeoverOwner } from "~/features/computer/pending-takeover";
import { useSessionsStore } from "~/state/sessions-store";

export function usePendingTakeover(owner: TakeoverOwner): Item | null {
  return useSessionsStore((state) => pendingTakeoverOf(state.itemsBySession, owner));
}
