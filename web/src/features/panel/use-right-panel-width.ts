import { useState } from "react";

import {
  rightPanelDefaultWidth,
  rightPanelMaxWidth,
  rightPanelMinWidth,
} from "~/features/panel/right-panel-bounds";
import { useResizableWidth } from "~/lib/use-resizable-width";

const rightPanelWidthStorageKey = "miko.rightPanelWidth";

export function useRightPanelWidth() {
  const [maxWidth, setMaxWidth] = useState(() => rightPanelMaxWidth(window.innerWidth));
  const resizable = useResizableWidth({
    storageKey: rightPanelWidthStorageKey,
    defaultWidth: rightPanelDefaultWidth(window.innerWidth),
    minWidth: rightPanelMinWidth,
    maxWidth,
    edge: "left",
  });

  const observeRow = (host: HTMLElement | null) => {
    const row = host?.parentElement;
    if (!host || !row) return undefined;
    const view = host.ownerDocument.defaultView ?? window;
    const measure = () => setMaxWidth(rightPanelMaxWidth(view.innerWidth, row.clientWidth));
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(row);
    view.addEventListener("resize", measure);
    return () => {
      observer.disconnect();
      view.removeEventListener("resize", measure);
    };
  };

  return { ...resizable, minWidth: rightPanelMinWidth, maxWidth, observeRow };
}
