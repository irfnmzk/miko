import type { ComponentProps } from "react";

import type { ResizeHandlers } from "~/lib/resize-drag";
import { cn } from "~/lib/utils";

interface ResizeHandleProps extends Pick<
  ComponentProps<"div">,
  "tabIndex" | "onKeyDown" | "aria-valuenow" | "aria-valuemin" | "aria-valuemax"
> {
  handlers: ResizeHandlers;
  edge?: "left" | "top";
  className?: string;
  label?: string;
}

const edgeClassNames = {
  left: "group absolute inset-y-0 left-0 z-40 w-1 cursor-col-resize touch-none select-none any-pointer-coarse:w-2",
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
      {edge === "left" ? (
        <span
          aria-hidden
          className="pointer-events-none absolute inset-y-0 left-0 w-px -translate-x-1/2 bg-transparent transition-colors duration-150 group-hover:bg-border group-focus-visible:bg-primary/60 group-active:bg-primary/60"
        />
      ) : null}
    </div>
  );
}
