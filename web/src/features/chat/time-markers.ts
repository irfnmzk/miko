import type { TimelineRow } from "~/features/chat/timeline-rows";
import { dayKey } from "~/lib/chat-time";

const pauseMilliseconds = 30 * 60 * 1000;

function rowTime(row: TimelineRow): string | null {
  if ("item" in row) return row.item.createdAt;
  if (row.kind === "work") return row.entries[0]?.createdAt ?? null;
  return null;
}

function startsNewStretch(time: string, previous: string | null): boolean {
  if (previous === null) return true;
  if (dayKey(time) !== dayKey(previous)) return true;
  return new Date(time).getTime() - new Date(previous).getTime() >= pauseMilliseconds;
}

export function withTimeMarkers(rows: TimelineRow[]): TimelineRow[] {
  const marked: TimelineRow[] = [];
  let previous: string | null = null;
  for (const row of rows) {
    const time = rowTime(row);
    if (time !== null && dayKey(time) !== "") {
      if (startsNewStretch(time, previous)) {
        marked.push({ kind: "time", id: `time:${row.id}`, date: time });
      }
      previous = time;
    }
    marked.push(row);
  }
  return marked;
}
