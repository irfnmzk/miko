import type { TimelineRow } from "~/features/chat/timeline-rows";

export type FoldTimelineRow = Extract<TimelineRow, { kind: "turn-fold" }>;

export interface FoldGroupRow {
  kind: "fold-group";
  id: string;
  fold: FoldTimelineRow;
  rows: TimelineRow[];
}

export type ChatRow = TimelineRow | FoldGroupRow;

const foldPrefix = "turn-fold:";

export function withoutFolds(expandedIds: ReadonlySet<string>): ReadonlySet<string> {
  return new Set([...expandedIds].filter((id) => !id.startsWith(foldPrefix)));
}

export function groupFoldedRows(
  expandedRows: TimelineRow[],
  collapsedRows: TimelineRow[],
): ChatRow[] {
  const outside = new Set(collapsedRows.map((row) => row.id));
  const grouped: ChatRow[] = [];
  let group: FoldGroupRow | null = null;
  for (const row of expandedRows) {
    if (row.kind === "turn-fold" && row.expanded) {
      group = { kind: "fold-group", id: row.id, fold: row, rows: [] };
      grouped.push(group);
      continue;
    }
    if (group !== null && !outside.has(row.id)) {
      group.rows.push(row);
      continue;
    }
    group = null;
    grouped.push(row);
  }
  return grouped;
}
