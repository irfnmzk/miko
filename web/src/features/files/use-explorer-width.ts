import { type KeyboardEvent, useState } from "react";

import {
  explorerDefaultWidth,
  explorerMaxWidthFor,
  explorerMinWidth,
  explorerWidthForKey,
} from "~/features/files/explorer-bounds";
import { useResizableWidth } from "~/lib/use-resizable-width";

const explorerWidthStorageKey = "miko.fileExplorerWidth";

export function useExplorerWidth() {
  const [maxWidth, setMaxWidth] = useState(explorerMaxWidthFor(Infinity));
  const { width, setWidth, handlers } = useResizableWidth({
    storageKey: explorerWidthStorageKey,
    defaultWidth: explorerDefaultWidth,
    minWidth: explorerMinWidth,
    maxWidth,
    edge: "left",
  });

  const observeRow = (host: HTMLElement | null) => {
    const row = host?.parentElement;
    if (!host || !row) return undefined;
    const measure = () => setMaxWidth(explorerMaxWidthFor(row.clientWidth));
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(row);
    return () => observer.disconnect();
  };

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const nextWidth = explorerWidthForKey(event.key, width, {
      min: explorerMinWidth,
      max: maxWidth,
    });
    if (nextWidth === null) return;
    event.preventDefault();
    event.stopPropagation();
    setWidth(nextWidth);
  };

  return { width, minWidth: explorerMinWidth, maxWidth, handlers, observeRow, handleKeyDown };
}
