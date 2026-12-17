import type { TimelineRow } from "~/features/chat/timeline-rows";
import type { PageView } from "~/features/pages/collect-pages";

function sameValue(first: unknown, second: unknown): boolean {
  if (first === second) return true;
  if (!Array.isArray(first) || !Array.isArray(second)) return false;
  return first.length === second.length && first.every((entry, index) => entry === second[index]);
}

export function sameTimelineRow(first: TimelineRow, second: TimelineRow): boolean {
  if (first === second) return true;
  const firstFields = Object.entries(first);
  const secondFields = new Map<string, unknown>(Object.entries(second));
  if (firstFields.length !== secondFields.size) return false;
  return firstFields.every(([key, value]) => sameValue(value, secondFields.get(key)));
}

export function samePageView(first: PageView, second: PageView): boolean {
  if (first === second) return true;
  if (first.version !== second.version) return false;
  if (first.latestItemOf.size !== second.latestItemOf.size) return false;
  for (const [file, itemId] of first.latestItemOf) {
    if (second.latestItemOf.get(file) !== itemId) return false;
  }
  return true;
}
