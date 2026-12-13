import { cn } from "~/lib/utils";

export const workLogFocusRingClassName =
  "rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/70";

export const failedToolIconClassName = "text-tool-error-icon/40";

export const monoClassName =
  "font-mono text-(length:--font-size-code,var(--text-2xs)) leading-relaxed whitespace-pre-wrap break-words select-text";

export function workLogRowClassName(grouped: boolean, interactive: boolean, focusable: boolean) {
  return cn(
    "group/timeline-row relative w-full min-w-0 rounded-md px-0.5 text-left transition-colors",
    grouped ? "py-0" : "py-0.5",
    interactive && "cursor-pointer",
    focusable && workLogFocusRingClassName,
  );
}
