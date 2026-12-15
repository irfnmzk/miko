import type { Item } from "~/api/types";
import { EmptyTimeline } from "~/features/chat/empty-timeline";
import { pageVersion } from "~/features/pages/page-version";
import { TimelineRowContent } from "~/features/chat/timeline-row-content";
import { TimelineRowFrame } from "~/features/chat/timeline-row-frame";
import { buildTimelineRows, timelineRowSpacing } from "~/features/chat/timeline-rows";
import { withTimeMarkers } from "~/features/chat/time-markers";
import { useExpandedIds } from "~/features/chat/use-expanded-ids";
import { useFollowEnd } from "~/features/chat/use-follow-end";

interface MessagesTimelineProps {
  sessionId: string;
  items: Item[];
  running: boolean;
  error: string | null;
  bottomInset: number;
  showActivity: boolean;
}

export function MessagesTimeline({
  sessionId,
  items,
  running,
  error,
  bottomInset,
  showActivity,
}: MessagesTimelineProps) {
  const { scrollRef, handleScroll } = useFollowEnd(sessionId);
  const { expandedIds, toggle } = useExpandedIds();
  const rows = withTimeMarkers(
    buildTimelineRows({ items, running, error, expandedIds, showActivity }),
  );
  const version = pageVersion(items, running);

  if (rows.length === 0) return <EmptyTimeline bottomInset={bottomInset} />;

  return (
    <div
      ref={scrollRef}
      onScroll={handleScroll}
      className="messages-timeline-scroll topbar-scroll-fade relative min-h-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain [overflow-anchor:none]"
      style={{ paddingBottom: bottomInset }}
    >
      <div className="h-[var(--workspace-titlebar-scroll-fade-height)]" />
      {rows.map((row) => (
        <TimelineRowFrame key={row.id} spacingClassName={timelineRowSpacing(row)}>
          <TimelineRowContent row={row} pageVersion={version} onToggle={toggle} />
        </TimelineRowFrame>
      ))}
      <div aria-hidden className="h-6" />
    </div>
  );
}
