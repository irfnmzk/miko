import { useEffect, useLayoutEffect, useRef } from "react";

const followThresholdPx = 80;
const rowSelector = ".messages-timeline-row-frame";

interface ReadingAnchor {
  row: Element;
  offset: number;
}

function isNearEnd(element: HTMLElement): boolean {
  return element.scrollHeight - element.scrollTop - element.clientHeight < followThresholdPx;
}

function pinToEnd(element: HTMLElement) {
  element.scrollTop = element.scrollHeight;
}

function offsetInView(row: Element, element: HTMLElement): number {
  return row.getBoundingClientRect().top - element.getBoundingClientRect().top;
}

function readingAnchor(element: HTMLElement): ReadingAnchor | null {
  const bounds = element.getBoundingClientRect();
  const probe = element.ownerDocument.elementFromPoint(
    bounds.left + bounds.width / 2,
    bounds.top + Math.min(48, bounds.height / 2),
  );
  const row = probe?.closest(rowSelector);
  if (!row || !element.contains(row)) return null;
  return { row, offset: offsetInView(row, element) };
}

function keepPlace(element: HTMLElement, following: boolean, anchor: ReadingAnchor | null) {
  if (following) {
    pinToEnd(element);
    return;
  }
  if (anchor === null || !element.contains(anchor.row)) return;
  element.scrollTop += offsetInView(anchor.row, element) - anchor.offset;
}

export function useFollowEnd(sessionId: string) {
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const followingRef = useRef(true);
  const anchorRef = useRef<ReadingAnchor | null>(null);
  const sessionRef = useRef<string | null>(null);
  const observedRef = useRef<{ element: HTMLElement; observer: ResizeObserver } | null>(null);

  useLayoutEffect(() => {
    const element = scrollRef.current;
    if (element === null) return;
    const sessionChanged = sessionRef.current !== sessionId;
    sessionRef.current = sessionId;
    if (!sessionChanged && !followingRef.current) return;
    pinToEnd(element);
  });

  useEffect(() => {
    const element = scrollRef.current;
    if (observedRef.current?.element === element) return;
    observedRef.current?.observer.disconnect();
    observedRef.current = null;
    if (element === null) return;
    const observer = new ResizeObserver(() =>
      keepPlace(element, followingRef.current, anchorRef.current),
    );
    observer.observe(element);
    observedRef.current = { element, observer };
  });

  useEffect(
    () => () => {
      observedRef.current?.observer.disconnect();
      observedRef.current = null;
    },
    [],
  );

  function handleScroll() {
    const element = scrollRef.current;
    if (element === null) return;
    followingRef.current = isNearEnd(element);
    anchorRef.current = followingRef.current ? null : readingAnchor(element);
  }

  function stopFollowing() {
    followingRef.current = false;
  }

  return { scrollRef, handleScroll, stopFollowing };
}
