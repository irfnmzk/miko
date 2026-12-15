import type { RefObject } from "react";
import { useEffect } from "react";

import { clearFocusItem, useFocusItemStore } from "~/state/focus-item-store";

export function useFocusItemScroll(
  scrollRef: RefObject<HTMLDivElement | null>,
  rowCount: number,
  onFocused: () => void,
) {
  const itemId = useFocusItemStore((state) => state.itemId);

  useEffect(() => {
    if (itemId === null || rowCount === 0) return;
    const target = scrollRef.current?.querySelector(`[data-item-id="${CSS.escape(itemId)}"]`);
    if (target === null || target === undefined) return;
    onFocused();
    target.scrollIntoView({ block: "center" });
    clearFocusItem();
  }, [itemId, rowCount, scrollRef, onFocused]);
}
