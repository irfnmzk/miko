import type { LegendListRef } from "@legendapp/list/react-native";
import { useEffect, useRef } from "react";
import type { LayoutChangeEvent, NativeScrollEvent, NativeSyntheticEvent } from "react-native";

import { edgeScrollOffset } from "@/bots/bot-drag-layout";

const longestFrame = 32;

interface EdgeScrollOptions {
  contentHeight: number;
  coveredBottom: number;
  onScrolled: () => void;
}

export function useEdgeScroll(options: EdgeScrollOptions) {
  const latest = useRef(options);
  const list = useRef<LegendListRef>(null);
  const viewport = useRef({ height: 0, offset: 0 });
  const finger = useRef<number | null>(null);
  const frame = useRef<number | null>(null);
  const lastFrameAt = useRef(0);

  useEffect(() => {
    latest.current = options;
  });

  function nextOffset(elapsed: number): number {
    const { height, offset } = viewport.current;
    if (finger.current === null) return offset;
    return edgeScrollOffset({
      finger: finger.current,
      offset,
      visibleHeight: height - latest.current.coveredBottom,
      contentHeight: latest.current.contentHeight,
      elapsed,
    });
  }

  function scrollFrame(now: number) {
    frame.current = null;
    const offset = nextOffset(Math.min(now - lastFrameAt.current, longestFrame));
    lastFrameAt.current = now;
    if (offset !== viewport.current.offset) {
      viewport.current.offset = offset;
      void list.current?.scrollToOffset({ offset, animated: false });
      latest.current.onScrolled();
    }
    scrollWhileAtEdge();
  }

  function scrollWhileAtEdge() {
    if (frame.current !== null || nextOffset(1) === viewport.current.offset) return;
    frame.current = requestAnimationFrame(scrollFrame);
  }

  function onLayout(event: LayoutChangeEvent) {
    viewport.current.height = event.nativeEvent.layout.height;
  }

  function onScroll(event: NativeSyntheticEvent<NativeScrollEvent>) {
    viewport.current.offset = event.nativeEvent.contentOffset.y;
  }

  function follow(fingerY: number) {
    if (frame.current === null) lastFrameAt.current = performance.now();
    finger.current = fingerY;
    scrollWhileAtEdge();
  }

  function stop() {
    finger.current = null;
    if (frame.current !== null) cancelAnimationFrame(frame.current);
    frame.current = null;
  }

  useEffect(
    () => () => {
      if (frame.current !== null) cancelAnimationFrame(frame.current);
    },
    [],
  );

  return { list, viewport, onLayout, onScroll, follow, stop };
}
