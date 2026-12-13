import type { ComponentProps, ReactNode } from "react";

import { workLogFocusRingClassName } from "~/features/chat/work-log-classes";
import { cn } from "~/lib/utils";

export interface WorkLogLineContent {
  icon?: ReactNode;
  label: ReactNode;
  trailing?: ReactNode;
  wrapLabel?: boolean;
}

export type WorkLogLineProps = Omit<ComponentProps<"div">, "className" | "style" | "children">;

export function WorkLogLine({
  icon,
  label,
  trailing,
  wrapLabel,
  ...lineProps
}: WorkLogLineContent & WorkLogLineProps) {
  return (
    <div
      {...lineProps}
      className={cn(
        "flex min-h-6 min-w-0 gap-1.5 text-sm leading-relaxed select-none [&_*]:select-none",
        wrapLabel ? "items-start" : "items-center",
        lineProps.role === "button" && workLogFocusRingClassName,
      )}
    >
      <div className="flex min-w-0 flex-1 items-baseline gap-1.5">
        {icon ? (
          <span className="relative w-6 shrink-0 leading-0">
            <span className="inline-block size-6 overflow-hidden align-[calc(0.5cap_-_0.75rem)]">
              <span className="flex size-full items-center justify-center">{icon}</span>
            </span>
          </span>
        ) : null}
        <div
          className={cn(
            "min-w-0 flex-1 text-secondary-label",
            wrapLabel ? "wrap-anywhere" : "truncate [&_*]:whitespace-nowrap",
          )}
        >
          {label}
        </div>
      </div>
      {trailing}
    </div>
  );
}
