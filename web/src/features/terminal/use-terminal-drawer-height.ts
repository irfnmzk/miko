import { type PointerEvent, useLayoutEffect, useRef, useState } from "react";

import {
  clampDrawerHeight,
  defaultDrawerHeight,
  type DrawerLayout,
  minimumDrawerHeight,
  readDrawerLayout,
  terminalDrawerMaxHeight,
} from "~/features/terminal/terminal-drawer-height";
import { observeResize } from "~/lib/observe-resize";
import { createResizeDrag, type ResizeBounds, type ResizeHandlers } from "~/lib/resize-drag";
import { readStoredSize, writeStoredSize } from "~/lib/stored-size";

const heightStorageKey = "miko.terminalDrawerHeight";
export const dragHeightProperty = "--terminal-drawer-drag-height";

function sameHeightBudget(left: DrawerLayout, right: DrawerLayout): boolean {
  return (
    left.viewportHeight === right.viewportHeight &&
    left.chatColumnHeight === right.chatColumnHeight &&
    left.headerHeight === right.headerHeight
  );
}

function boundsFor(maxHeight: number): ResizeBounds {
  return { min: Math.min(minimumDrawerHeight, maxHeight), max: maxHeight };
}

function useDrawerLayout(visible: boolean) {
  const drawerRef = useRef<HTMLElement | null>(null);
  const [layout, setLayout] = useState<DrawerLayout>(() => readDrawerLayout(null));

  useLayoutEffect(() => {
    if (!visible) return undefined;
    const column = drawerRef.current?.closest<HTMLElement>("[data-chat-column]") ?? null;
    const measure = () =>
      setLayout((current) => {
        const next = readDrawerLayout(column);
        return sameHeightBudget(current, next) ? current : next;
      });
    measure();
    const header = column?.querySelector<HTMLElement>("[data-chat-header]");
    const stopObserving = column
      ? observeResize(header ? [column, header] : column, measure)
      : null;
    window.addEventListener("resize", measure);
    return () => {
      stopObserving?.();
      window.removeEventListener("resize", measure);
    };
  }, [visible]);

  return { drawerRef, layout };
}

export function useTerminalDrawerHeight({
  composerHeight,
  visible,
}: {
  composerHeight: number;
  visible: boolean;
}) {
  const { drawerRef, layout } = useDrawerLayout(visible);
  const [storedHeight, setStoredHeight] = useState(
    () => readStoredSize(window.localStorage, heightStorageKey) ?? defaultDrawerHeight,
  );
  const [drag] = useState(createResizeDrag);
  const maxHeight = terminalDrawerMaxHeight({ ...layout, composerHeight });
  const height = clampDrawerHeight(storedHeight, maxHeight);

  const commitHeight = (nextHeight: number) => {
    setStoredHeight(nextHeight);
    writeStoredSize(window.localStorage, heightStorageKey, nextHeight);
  };

  const onPointerDown = (event: PointerEvent<HTMLElement>) =>
    drag.begin(event, (start) => {
      const drawer = start.currentTarget.parentElement;
      return {
        size: height,
        edge: "top",
        bounds: boundsFor(maxHeight),
        resize(nextHeight) {
          drawer?.style.setProperty(dragHeightProperty, `${nextHeight}px`);
          return nextHeight;
        },
        finish(finalHeight, moved) {
          if (moved) commitHeight(finalHeight);
        },
        cleanup() {
          drawer?.style.removeProperty(dragHeightProperty);
        },
      };
    });

  useLayoutEffect(() => {
    drag.refresh(boundsFor(maxHeight));
  }, [drag, maxHeight]);

  return {
    drawerRef,
    height,
    handlers: {
      ref: drag.ref,
      onPointerDown,
      onPointerMove: drag.onPointerMove,
      onPointerUp: drag.onPointerUp,
      onPointerCancel: drag.onPointerCancel,
      onLostPointerCapture: drag.onLostPointerCapture,
    } satisfies ResizeHandlers,
  };
}
