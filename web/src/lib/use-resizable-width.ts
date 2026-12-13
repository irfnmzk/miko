import { type PointerEvent, useLayoutEffect, useState } from "react";

import { clampToBounds, createResizeDrag, type ResizeHandlers } from "~/lib/resize-drag";
import { readStoredSize, writeStoredSize } from "~/lib/stored-size";

export const resizableWidthProperty = "--resizable-width";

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
    readStoredSize(window.localStorage, storageKey),
  );
  const [drag] = useState(createResizeDrag);
  const bounds = { min: minWidth, max: Math.max(minWidth, maxWidth) };
  const width = clampToBounds(storedWidth ?? defaultWidth, bounds);

  const commitWidth = (nextWidth: number) => {
    setStoredWidth(nextWidth);
    writeStoredSize(window.localStorage, storageKey, nextWidth);
  };

  const onPointerDown = (event: PointerEvent<HTMLElement>) =>
    drag.begin(event, (start) => {
      const host = start.currentTarget.parentElement;
      host?.style.setProperty("transition-property", "none");
      return {
        size: width,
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
    } satisfies ResizeHandlers,
  };
}
