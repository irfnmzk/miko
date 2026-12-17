import type { ReactNode } from "react";

import { ResizeHandle } from "~/components/ui/resize-handle";
import { useSidePanelMotion } from "~/features/panel/side-panel-context";
import { useRightPanelWidth } from "~/features/panel/use-right-panel-width";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";

const threadPaneStorageKey = "miko.threadPaneWidth";
const threadPaneDefaultFraction = 0.5;

function threadPaneWidth() {
  return {
    storageKey: threadPaneStorageKey,
    defaultWidth: Math.floor(window.innerWidth * threadPaneDefaultFraction),
  };
}

export function SidePane({ label, children }: { label: string; children: ReactNode }) {
  const panelWidth = useRightPanelWidth(threadPaneWidth());
  const motion = useSidePanelMotion();

  return (
    <aside
      ref={panelWidth.observeRow}
      aria-label={label}
      className={cn(
        "relative flex h-full min-h-0 min-w-0 max-w-full shrink-0 self-stretch border-l border-foreground/15 bg-background",
        motion.className,
      )}
      onAnimationEnd={motion.onAnimationEnd}
      style={{
        [resizableWidthProperty]: `${panelWidth.width}px`,
        width: `var(${resizableWidthProperty})`,
      }}
      data-right-panel
    >
      <ResizeHandle
        handlers={panelWidth.handlers}
        label="Resize thread"
        aria-valuenow={panelWidth.width}
        aria-valuemin={panelWidth.minWidth}
        aria-valuemax={panelWidth.maxWidth}
      />
      {children}
    </aside>
  );
}
