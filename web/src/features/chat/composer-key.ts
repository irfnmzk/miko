import type { KeyboardEvent } from "react";

export function isPlainEnter(event: KeyboardEvent<HTMLTextAreaElement>): boolean {
  if (event.nativeEvent.isComposing) return false;
  return event.key === "Enter" && !event.shiftKey && !event.altKey;
}
