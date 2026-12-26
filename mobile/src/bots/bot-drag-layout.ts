import type { BotListRow } from "@/bots/bot-list-rows";
import type { GroupPlace } from "@/bots/bot-order";

export interface PlacedRow {
  row: BotListRow;
  offset: number;
  height: number;
}

export interface DropPlace extends GroupPlace {
  insertionOffset: number;
}

export interface EdgeScroll {
  finger: number;
  offset: number;
  visibleHeight: number;
  contentHeight: number;
  elapsed: number;
}

const edgeSize = 48;
const pixelsPerMillisecond = 0.5;
const avatarHeight = 36;
const labelLine = 17;
const primaryLine = 23;
const secondaryLine = 19;
const lineGap = 2;

export function rowHeight(kind: BotListRow["kind"], fontScale: number): number {
  const label = Math.ceil(labelLine * fontScale);
  const primary = Math.ceil(primaryLine * fontScale);
  const secondary = Math.ceil(secondaryLine * fontScale);
  if (kind === "workspace") return 24 + secondary;
  if (kind === "heading") return 16 + label;
  if (kind === "empty") return 12 + label;
  return 24 + Math.max(avatarHeight, primary + lineGap + secondary);
}

export function placeRows(rows: readonly BotListRow[], fontScale: number): PlacedRow[] {
  let offset = 0;
  return rows.map((row) => {
    const placed = { row, offset, height: rowHeight(row.kind, fontScale) };
    offset += placed.height;
    return placed;
  });
}

export function bottomOf(placed: PlacedRow | undefined): number {
  return placed === undefined ? 0 : placed.offset + placed.height;
}

export function layoutVersion(rows: readonly BotListRow[], fontScale: number): string {
  return [fontScale, ...rows.map((row) => `${row.key}@${row.groupId}`)].join("|");
}

function insertionOffset(
  group: readonly PlacedRow[],
  others: readonly PlacedRow[],
  index: number,
): number {
  if (index > 0) return bottomOf(others[index - 1]);
  const firstBot = group.find(({ row }) => row.kind === "bot");
  return firstBot === undefined ? bottomOf(group.at(-1)) : firstBot.offset;
}

function groupAt(allowed: readonly PlacedRow[], contentY: number): string | null {
  const found = allowed.findIndex((placed) => contentY < bottomOf(placed));
  const target = allowed.at(found);
  if (target === undefined) return null;
  const overTopOfHeading =
    target.row.kind === "heading" && contentY < target.offset + target.height / 2;
  const above = overTopOfHeading ? allowed[found - 1] : undefined;
  return (above ?? target).row.groupId;
}

export function dropPlaceAt(
  rows: readonly PlacedRow[],
  source: PlacedRow,
  contentY: number,
): DropPlace | null {
  const allowed = rows.filter(
    ({ row }) => row.server === source.row.server && row.groupId !== null,
  );
  const groupId = groupAt(allowed, contentY);
  if (groupId === null) return null;
  const group = allowed.filter(({ row }) => row.groupId === groupId);
  const others = group.filter(({ row }) => row.kind === "bot" && row.key !== source.row.key);
  const index = others.filter(({ offset, height }) => offset + height / 2 < contentY).length;
  return { groupId, index, insertionOffset: insertionOffset(group, others, index) };
}

export function gapOffset(
  rowOffset: number,
  source: PlacedRow | null,
  insertion: number | null,
): number {
  if (source === null || insertion === null || rowOffset === source.offset) return 0;
  if (insertion <= source.offset) {
    return rowOffset >= insertion && rowOffset < source.offset ? source.height : 0;
  }
  return rowOffset > source.offset && rowOffset < insertion ? -source.height : 0;
}

function edgeSpeed(finger: number, visibleHeight: number): number {
  if (finger < edgeSize) return -Math.min(1, (edgeSize - finger) / edgeSize);
  const intoBottom = finger - (visibleHeight - edgeSize);
  return intoBottom > 0 ? Math.min(1, intoBottom / edgeSize) : 0;
}

export function edgeScrollOffset(scroll: EdgeScroll): number {
  const speed = edgeSpeed(scroll.finger, scroll.visibleHeight);
  if (speed === 0) return scroll.offset;
  const maximum = Math.max(0, scroll.contentHeight - scroll.visibleHeight);
  const wanted = scroll.offset + speed * scroll.elapsed * pixelsPerMillisecond;
  return Math.max(0, Math.min(maximum, wanted));
}
