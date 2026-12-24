import type { RefObject } from "react";
import { useEffect } from "react";
import type { LegendListRef } from "@legendapp/list/react";

import { rowIncludesItem, type TimelineRow } from "~/features/chat/timeline-rows";
import { clearFocusItem, useFocusItemStore } from "~/state/focus-item-store";

export function useFocusItemScroll(
  listRef: RefObject<LegendListRef | null>,
  sessionId: string,
  rows: TimelineRow[],
  loadItemsAround: (sessionId: string, itemId: string) => Promise<void>,
) {
  const itemId = useFocusItemStore((state) => state.itemId);

  useEffect(() => {
    if (itemId === null || rows.length === 0) return;
    const index = rows.findIndex((row) => rowIncludesItem(row, itemId));
    if (index === -1) {
      loadItemsAround(sessionId, itemId).catch((error: unknown) => {
        console.error("Could not load the focused item.", error);
      });
      return;
    }
    void listRef.current?.scrollToIndex({ index, viewPosition: 0.5 });
    clearFocusItem();
  }, [itemId, listRef, loadItemsAround, rows, sessionId]);
}
