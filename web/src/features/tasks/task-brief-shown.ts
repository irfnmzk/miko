import type { Item } from "~/api/types";
import { ThreadEventRequest } from "~/api/types";

export function taskBriefShown(items: readonly Item[]): boolean {
  return !items.some((item) => item.thread?.event === ThreadEventRequest);
}
