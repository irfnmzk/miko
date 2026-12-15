import { useLayoutEffect, useRef } from "react";

const followThresholdPx = 80;

function isNearEnd(element: HTMLElement): boolean {
  return element.scrollHeight - element.scrollTop - element.clientHeight < followThresholdPx;
}

export function useFollowEnd(sessionId: string) {
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const followingRef = useRef(true);
  const sessionRef = useRef<string | null>(null);

  useLayoutEffect(() => {
    const element = scrollRef.current;
    if (element === null) return;
    const sessionChanged = sessionRef.current !== sessionId;
    sessionRef.current = sessionId;
    if (!sessionChanged && !followingRef.current) return;
    element.scrollTop = element.scrollHeight;
  });

  function handleScroll() {
    const element = scrollRef.current;
    if (element === null) return;
    followingRef.current = isNearEnd(element);
  }

  function stopFollowing() {
    followingRef.current = false;
  }

  return { scrollRef, handleScroll, stopFollowing };
}
