import { memo } from "react";

import { samePageView, sameTimelineRow } from "~/features/chat/same-timeline-row";
import { TimelineRowContent } from "~/features/chat/timeline-row-content";
import { TimelineRowFrame } from "~/features/chat/timeline-row-frame";
import { rowItemId, timelineRowSpacing, type TimelineRow } from "~/features/chat/timeline-rows";
import type { PageView } from "~/features/pages/collect-pages";

interface TimelineRowViewProps {
  row: TimelineRow;
  pages: PageView;
  onToggle: (id: string) => void;
}

function TimelineRowViewBody({ row, pages, onToggle }: TimelineRowViewProps) {
  return (
    <TimelineRowFrame spacingClassName={timelineRowSpacing(row)} itemId={rowItemId(row)}>
      <TimelineRowContent row={row} pages={pages} onToggle={onToggle} />
    </TimelineRowFrame>
  );
}

function sameRowView(previous: TimelineRowViewProps, next: TimelineRowViewProps): boolean {
  if (previous.onToggle !== next.onToggle) return false;
  if (!sameTimelineRow(previous.row, next.row)) return false;
  return next.row.kind !== "assistant" || samePageView(previous.pages, next.pages);
}

export const TimelineRowView = memo(TimelineRowViewBody, sameRowView);
