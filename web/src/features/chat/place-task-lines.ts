import type { Item } from "~/api/types";
import { ItemMessage, ThreadEventStarted } from "~/api/types";

function isTaskLine(item: Item): boolean {
  return item.thread?.event === ThreadEventStarted;
}

function linkOf(line: Item): string {
  const taskId = line.thread?.taskId ?? "";
  if (taskId !== "") return `(task:${taskId})`;
  return `[${line.thread?.title ?? ""}](task:`;
}

function namesTask(item: Item, line: Item): boolean {
  if (item.kind !== ItemMessage || item.role !== "assistant" || item.thread !== undefined)
    return false;
  if (item.botId !== undefined && item.botId !== "" && item.botId !== line.thread?.botId)
    return false;
  return item.text.includes(linkOf(line));
}

export interface ArrangedItems {
  items: Item[];
  attached: Map<string, Item[]>;
}

function anchorsOf(items: readonly Item[], lines: readonly Item[]): Map<string, Item> {
  const anchors = new Map<string, Item>();
  for (const line of lines) {
    const anchor = items.find((item) => namesTask(item, line));
    if (anchor !== undefined) anchors.set(line.id, anchor);
  }
  return anchors;
}

export function arrangeTaskLines(items: readonly Item[]): ArrangedItems {
  const lines = items.filter(isTaskLine);
  const attached = new Map<string, Item[]>();
  if (lines.length === 0) return { items: [...items], attached };
  const anchors = anchorsOf(items, lines);
  const arranged: Item[] = [];
  for (const item of items) {
    if (anchors.has(item.id)) continue;
    const own = lines.filter((line) => anchors.get(line.id) === item);
    if (own.length > 0) attached.set(item.id, own);
    arranged.push(item);
  }
  return { items: arranged, attached };
}
