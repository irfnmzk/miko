import type { Item } from "~/api/types";

export function pageVersion(items: readonly Item[], running: boolean): string {
  let end = items.length;
  if (running) {
    end = items.findLastIndex((item) => item.kind === "message" && item.role === "user");
    if (end < 0) end = 0;
  }
  const item = items[end - 1];
  return item === undefined ? "" : String(Date.parse(item.updatedAt) || item.updatedAt);
}
