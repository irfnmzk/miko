import { type PointerEvent, useLayoutEffect, useState } from "react";

import { clampToBounds, createResizeDrag } from "~/lib/resize-drag";
import { readStoredWidth, writeStoredWidth } from "~/lib/stored-width";

export const resizableWidthProperty = "--resizable-width";

export interface ResizableWidthHandlers {
  readonly ref: (node: HTMLElement | null) => (() => void) | undefined;
  readonly onPointerDown: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerMove: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerUp: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerCancel: (event: PointerEvent<HTMLElement>) => void;
  readonly onLostPointerCapture: (event: PointerEvent<HTMLElement>) => void;
}

export interface ResizableWidthOptions {
  readonly storageKey: string;
  readonly defaultWidth: number;
  readonly minWidth: number;
  readonly maxWidth: number;
  readonly edge: "left" | "right";
}

export function useResizableWidth({
  storageKey,
  defaultWidth,
  minWidth,
  maxWidth,
  edge,
}: ResizableWidthOptions) {
  const [storedWidth, setStoredWidth] = useState(() =>
    readStoredWidth(window.localStorage, storageKey),
  );
  const [drag] = useState(createResizeDrag);
  const bounds = { min: minWidth, max: Math.max(minWidth, maxWidth) };
  const width = clampToBounds(storedWidth ?? defaultWidth, bounds);

  const commitWidth = (nextWidth: number) => {
    setStoredWidth(nextWidth);
    writeStoredWidth(window.localStorage, storageKey, nextWidth);
  };

  const onPointerDown = (event: PointerEvent<HTMLElement>) =>
    drag.begin(event, (start) => {
      const host = start.currentTarget.parentElement;
      host?.style.setProperty("transition-property", "none");
      return {
        width,
        edge,
        bounds,
        resize(nextWidth) {
          host?.style.setProperty(resizableWidthProperty, `${nextWidth}px`);
          return nextWidth;
        },
        finish(finalWidth, moved) {
          if (moved) commitWidth(finalWidth);
          else host?.style.setProperty(resizableWidthProperty, `${width}px`);
        },
        cleanup(committed) {
          host?.style.removeProperty("transition-property");
          if (!committed) host?.style.setProperty(resizableWidthProperty, `${width}px`);
        },
      };
    });

  useLayoutEffect(() => {
    drag.refresh({ min: minWidth, max: Math.max(minWidth, maxWidth) });
  }, [drag, minWidth, maxWidth]);

  return {
    width,
    setWidth: (nextWidth: number) => commitWidth(clampToBounds(nextWidth, bounds)),
    handlers: {
      ref: drag.ref,
      onPointerDown,
      onPointerMove: drag.onPointerMove,
      onPointerUp: drag.onPointerUp,
      onPointerCancel: drag.onPointerCancel,
      onLostPointerCapture: drag.onLostPointerCapture,
    } satisfies ResizableWidthHandlers,
  };
}
