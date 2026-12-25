import type { TimelineRow } from "~/features/chat/timeline-rows";

export interface ChatRow {
  id: string;
  main: TimelineRow;
  steps: TimelineRow[];
}

const foldPrefix = "turn-fold:";

export function withoutFolds(expandedIds: ReadonlySet<string>): ReadonlySet<string> {
  return new Set([...expandedIds].filter((id) => !id.startsWith(foldPrefix)));
}

export function groupFoldedRows(
  expandedRows: TimelineRow[],
  collapsedRows: TimelineRow[],
): ChatRow[] {
  const shownWhenClosed = new Set(collapsedRows.map((row) => row.id));
  const grouped: ChatRow[] = [];
  for (const row of expandedRows) {
    const previous = grouped.at(-1);
    if (previous !== undefined && !shownWhenClosed.has(row.id)) {
      previous.steps.push(row);
      continue;
    }
    grouped.push({ id: row.id, main: row, steps: [] });
  }
  return grouped;
}
