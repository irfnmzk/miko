import type { MouseEvent } from "react";

import { resizeMessage, sendToDesktop } from "~/features/desktop/desktop-bridge";

export const resizeEdges = [
  { edge: "n", className: "top-0 inset-x-3 h-1 cursor-n-resize" },
  { edge: "s", className: "bottom-0 inset-x-3 h-1 cursor-s-resize" },
  { edge: "e", className: "right-0 inset-y-3 w-1 cursor-e-resize" },
  { edge: "w", className: "left-0 inset-y-3 w-1 cursor-w-resize" },
  { edge: "nw", className: "top-0 left-0 size-3 cursor-nw-resize" },
  { edge: "ne", className: "top-0 right-0 size-3 cursor-ne-resize" },
  { edge: "sw", className: "bottom-0 left-0 size-3 cursor-sw-resize" },
  { edge: "se", className: "bottom-0 right-0 size-3 cursor-se-resize" },
] as const;

export function startResize(event: MouseEvent, edge: string): void {
  if (event.button !== 0) return;
  event.preventDefault();
  sendToDesktop(resizeMessage(edge));
}
