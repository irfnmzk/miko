import { type KeyboardEvent, useEffect, useState } from "react";

import {
  keyboardResizeStep,
  sidebarDefaultWidth,
  sidebarMaxWidth,
  sidebarMinWidth,
} from "~/components/ui/sidebar-bounds";
import { useResizableWidth } from "~/lib/use-resizable-width";

const sidebarWidthStorageKey = "miko.sidebarWidth";

function sidebarWrapperOf(handle: HTMLElement): HTMLElement | null {
  return handle.closest<HTMLElement>("[data-slot='sidebar-wrapper']");
}

export function useSidebarWidth() {
  const [maxWidth, setMaxWidth] = useState(() => sidebarMaxWidth(window.innerWidth));
  const resizable = useResizableWidth({
    storageKey: sidebarWidthStorageKey,
    defaultWidth: sidebarDefaultWidth,
    minWidth: sidebarMinWidth,
    maxWidth,
    edge: "right",
    property: "--sidebar-width",
    hostOf: sidebarWrapperOf,
  });

  useEffect(() => {
    const measure = () => setMaxWidth(sidebarMaxWidth(window.innerWidth));
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }, []);

  return {
    width: resizable.width,
    minWidth: sidebarMinWidth,
    maxWidth,
    handlers: resizable.handlers,
    onKeyDown: (event: KeyboardEvent<HTMLElement>) => {
      const step = keyboardResizeStep(event.key);
      if (step === 0) return;
      event.preventDefault();
      resizable.setWidth(resizable.width + step);
    },
    reset: () => resizable.setWidth(sidebarDefaultWidth),
  };
}

export type SidebarWidth = ReturnType<typeof useSidebarWidth>;
