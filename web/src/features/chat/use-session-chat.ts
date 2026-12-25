import { useEffect } from "react";

import type { Item, Session } from "~/api/types";
import { isItemPageLoaded, useSessionsStore } from "~/state/sessions-store";
import { refreshItems } from "~/state/sync";

const noItems: Item[] = [];

export interface SessionChat {
  session: Session | null;
  items: Item[];
  itemsLoaded: boolean;
  error: string | null;
}

export function useSessionChat(sessionId: string): SessionChat {
  const session = useSessionsStore(
    (state) => state.sessions.find((candidate) => candidate.id === sessionId) ?? null,
  );
  const loadedItems = useSessionsStore((state) => state.itemsBySession[sessionId]);
  const error = useSessionsStore((state) => state.errorBySession[sessionId] ?? null);

  useEffect(() => {
    if (isItemPageLoaded(sessionId)) return;
    refreshItems(sessionId).catch((loadError: unknown) => {
      console.error("Could not load the session.", loadError);
    });
  }, [sessionId]);

  return {
    session,
    items: loadedItems ?? noItems,
    itemsLoaded: loadedItems !== undefined,
    error,
  };
}
