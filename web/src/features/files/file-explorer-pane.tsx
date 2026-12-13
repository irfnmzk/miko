import type { CSSProperties, ReactNode } from "react";

import { ResizeHandle } from "~/components/ui/resize-handle";
import { useExplorerWidth } from "~/features/files/use-explorer-width";
import { resizableWidthProperty } from "~/lib/use-resizable-width";
import { cn } from "~/lib/utils";

export function FileExplorerPane({
  besideFile,
  children,
}: {
  besideFile: boolean;
  children: ReactNode;
}) {
  const explorer = useExplorerWidth();
  const style: CSSProperties | undefined = besideFile
    ? { [resizableWidthProperty]: `${explorer.width}px`, width: `var(${resizableWidthProperty})` }
    : undefined;
  return (
    <aside
      ref={explorer.observeRow}
      aria-label="File explorer"
      className={cn(
        "relative flex min-h-0 min-w-0 shrink-0 bg-background",
        besideFile ? "border-l border-border/60" : "flex-1",
      )}
      style={style}
    >
      {besideFile ? (
        <ResizeHandle
          handlers={explorer.handlers}
          label="Resize file explorer"
          tabIndex={0}
          aria-valuenow={explorer.width}
          aria-valuemin={explorer.minWidth}
          aria-valuemax={explorer.maxWidth}
          onKeyDown={explorer.handleKeyDown}
        />
      ) : null}
      {children}
    </aside>
  );
}
