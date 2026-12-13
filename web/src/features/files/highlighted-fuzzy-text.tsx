import type { ReactNode } from "react";

import { groupMatchRanges } from "~/features/files/file-picker-matches";

export function HighlightedFuzzyText({
  active,
  indices,
  value,
}: {
  active: boolean;
  indices: readonly number[];
  value: string;
}) {
  if (!active) return value;
  const parts: ReactNode[] = [];
  let cursor = 0;
  for (const [start, end] of groupMatchRanges(indices)) {
    if (cursor < start) parts.push(value.slice(cursor, start));
    parts.push(
      <strong className="font-semibold text-foreground" key={start}>
        {value.slice(start, end)}
      </strong>,
    );
    cursor = end;
  }
  if (cursor < value.length) parts.push(value.slice(cursor));
  return <span className="text-muted-foreground">{parts}</span>;
}
