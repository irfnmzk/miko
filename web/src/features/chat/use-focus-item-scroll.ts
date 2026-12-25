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
  loadItemsAround: (sessionId: string, itemId: string) => Promise<void>,
) {
  const itemId = useFocusItemStore((state) => state.itemId);
  const attemptRef = useRef<FocusLoadAttempt | null>(null);
  const mountedRef = useRef(false);
  const [, setLoadVersion] = useState(0);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
    };
  }, []);

  useEffect(() => {
    if (itemId === null) {
      attemptRef.current = null;
      return;
    }
    const action = nextFocusItemAction(rows, sessionId, itemId, attemptRef.current);
    if (action.kind === "scroll") {
      void listRef.current?.scrollToIndex({ index: action.index, viewPosition: 0.5 });
      clearFocusItem();
      return;
    }
    if (action.kind === "expand") {
      expand(action.id);
      return;
    }
    if (action.kind === "clear") {
      clearFocusItem();
      return;
    }
    if (action.kind === "wait") return;
    const attempt: FocusLoadAttempt = { key: action.key, complete: false };
    attemptRef.current = attempt;
    loadItemsAround(sessionId, itemId)
      .then(() => {
        if (!mountedRef.current || attemptRef.current !== attempt) return;
        attempt.complete = true;
        setLoadVersion((version) => version + 1);
      })
      .catch((error: unknown) => {
        if (!mountedRef.current || attemptRef.current !== attempt) return;
        console.error("Could not load the focused item.", error);
        clearFocusItem();
      });
  }, [expand, itemId, listRef, loadItemsAround, rows, sessionId]);
}
