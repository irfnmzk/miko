import type { Item } from "~/api/types";
import { ItemToolCall } from "~/api/types";

const fileChangingKinds = new Set(["edit", "delete", "move"]);

function isCompletedFileChange(item: Item): boolean {
  const toolCall = item.toolCall;
  if (item.kind !== ItemToolCall || toolCall === undefined) return false;
  return fileChangingKinds.has(toolCall.kind) && toolCall.status === "completed";
}

export function completedFileChangesKey(items: readonly Item[]): string {
  return items
    .filter(isCompletedFileChange)
    .map((item) => item.id)
    .join(",");
}
