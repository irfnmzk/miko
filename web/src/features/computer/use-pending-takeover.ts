import type { Item } from "~/api/types";
import { lastPendingTakeover } from "~/features/computer/pending-takeover";
import { useSessionsStore } from "~/state/sessions-store";

export function usePendingTakeover(sessionId: string): Item | null {
  return useSessionsStore((state) => lastPendingTakeover(state.itemsBySession[sessionId] ?? []));
}
