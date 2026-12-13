import { type UIEvent, useLayoutEffect, useRef } from "react";

const liveEdgePx = 4;

export function useFollowLiveScroll(followLive: boolean) {
  const scrollerRef = useRef<HTMLDivElement>(null);
  const atLiveEdgeRef = useRef(true);

  useLayoutEffect(() => {
    const scroller = scrollerRef.current;
    if (followLive && atLiveEdgeRef.current && scroller) {
      scroller.scrollTop = scroller.scrollHeight;
    }
  });

  function handleScroll(event: UIEvent<HTMLDivElement>) {
    const { scrollHeight, scrollTop, clientHeight } = event.currentTarget;
    atLiveEdgeRef.current = scrollHeight - scrollTop - clientHeight <= liveEdgePx;
  }

  return { scrollerRef, handleScroll };
}
