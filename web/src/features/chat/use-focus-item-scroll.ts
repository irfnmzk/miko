import type { LegendListRef } from "@legendapp/list/react";
import { useEffect, useRef, useState, type RefObject } from "react";

import { rowIncludesItem, type TimelineRow } from "~/features/chat/timeline-rows";
import { clearFocusItem, useFocusItemStore } from "~/state/focus-item-store";

interface FocusLoadAttempt {
  key: string;
  complete: boolean;
}

export type FocusItemAction =
  | { kind: "scroll"; index: number }
  | { kind: "expand"; id: string }
  | { kind: "load"; key: string }
  | { kind: "wait" }
  | { kind: "clear" };

function focusLoadKey(sessionId: string, itemId: string): string {
  return JSON.stringify([sessionId, itemId]);
}

export function nextFocusItemAction(
  rows: TimelineRow[],
  sessionId: string,
  itemId: string,
  attempt: FocusLoadAttempt | null,
): FocusItemAction {
  const index = rows.findIndex((row) => rowIncludesItem(row, itemId));
  if (index !== -1) return { kind: "scroll", index };
  const folded = rows.find(
    (row) => row.kind === "turn-fold" && !row.expanded && row.itemIds.includes(itemId),
  );
  if (folded !== undefined) return { kind: "expand", id: folded.id };
  const key = focusLoadKey(sessionId, itemId);
  if (attempt?.key !== key) return { kind: "load", key };
  return attempt.complete ? { kind: "clear" } : { kind: "wait" };
}

export function useFocusItemScroll(
  listRef: RefObject<LegendListRef | null>,
  sessionId: string,
  rows: TimelineRow[],
  expand: (id: string) => void,
  loadItemsAround: (
    sessionId: string,
    itemId: string,
    requestIsCurrent: () => boolean,
  ) => Promise<boolean>,
  cancelItemsAround: (sessionId: string) => void,
) {
  const itemId = useFocusItemStore((state) => state.itemId);
  const attemptRef = useRef<FocusLoadAttempt | null>(null);
  const mountedRef = useRef(false);
  const [, setLoadVersion] = useState(0);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      if (attemptRef.current === null) return;
      attemptRef.current = null;
      cancelItemsAround(sessionId);
    };
  }, [cancelItemsAround, sessionId]);

  useEffect(() => {
    function cancelAttempt() {
      if (attemptRef.current === null) return;
      attemptRef.current = null;
      cancelItemsAround(sessionId);
    }

    if (itemId === null) {
      cancelAttempt();
      return;
    }
    const action = nextFocusItemAction(rows, sessionId, itemId, attemptRef.current);
    if (action.kind === "scroll") {
      cancelAttempt();
      void listRef.current?.scrollToIndex({ index: action.index, viewPosition: 0.5 });
      clearFocusItem();
      return;
    }
    if (action.kind === "expand") {
      cancelAttempt();
      expand(action.id);
      return;
    }
    if (action.kind === "clear") {
      cancelAttempt();
      clearFocusItem();
      return;
    }
    if (action.kind === "wait") return;
    const attempt: FocusLoadAttempt = { key: action.key, complete: false };
    attemptRef.current = attempt;
    const requestIsCurrent = () =>
      mountedRef.current &&
      attemptRef.current === attempt &&
      useFocusItemStore.getState().itemId === itemId;
    loadItemsAround(sessionId, itemId, requestIsCurrent)
      .then((applied) => {
        if (!applied || !requestIsCurrent()) return;
        attempt.complete = true;
        setLoadVersion((version) => version + 1);
      })
      .catch((error: unknown) => {
        if (!requestIsCurrent()) return;
        attemptRef.current = null;
        console.error("Could not load the focused item.", error);
        clearFocusItem();
      });
  }, [cancelItemsAround, expand, itemId, listRef, loadItemsAround, rows, sessionId]);
}
