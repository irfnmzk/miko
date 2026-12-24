import type { ComponentProps } from "react";

import type { ResizeHandlers } from "~/lib/resize-drag";
import { cn } from "~/lib/utils";

interface ResizeHandleProps extends Pick<
  ComponentProps<"div">,
  "tabIndex" | "onKeyDown" | "onDoubleClick" | "aria-valuenow" | "aria-valuemin" | "aria-valuemax"
> {
  handlers: ResizeHandlers;
  edge?: "left" | "right" | "top";
  className?: string;
  label?: string;
}

const edgeClassNames = {
  left: "group/resize absolute inset-y-0 left-0 z-40 w-1 cursor-col-resize touch-none select-none any-pointer-coarse:w-2",
  right:
    "group/resize absolute inset-y-0 right-0 z-40 w-1 translate-x-1/2 cursor-col-resize touch-none select-none outline-none any-pointer-coarse:w-2",
  top: "absolute inset-x-0 top-0 z-20 h-1.5 cursor-row-resize touch-none any-pointer-coarse:h-4",
};

export function ResizeHandle({
  handlers,
  edge = "left",
  className,
  label,
  ...separatorProps
}: ResizeHandleProps) {
  return (
    <div
      role="separator"
      aria-label={label}
      aria-orientation={edge === "top" ? "horizontal" : "vertical"}
      data-resize-handle
      {...separatorProps}
      className={cn(edgeClassNames[edge], className)}
      {...handlers}
    >
      {edge === "top" ? null : (
        <span
          aria-hidden
          className={cn(
            "pointer-events-none absolute inset-y-0 w-px -translate-x-1/2 bg-transparent transition-colors duration-150 group-hover/resize:bg-border group-focus-visible/resize:bg-primary/60 group-active/resize:bg-primary/60",
            edge === "right" ? "left-1/2" : "left-0",
          )}
        />
      )}
    </div>
  );
}
