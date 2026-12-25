import type { ReactNode } from "react";

import type { Item } from "~/api/types";
import { EmptyTimeline } from "~/features/chat/empty-timeline";
import { pageView } from "~/features/pages/collect-pages";
import { pageVersion } from "~/features/pages/page-version";
import { TimelineRowFrame } from "~/features/chat/timeline-row-frame";
import { buildTimelineRows } from "~/features/chat/timeline-rows";
import { TimelineRowView } from "~/features/chat/timeline-row-view";
import { useFocusItemScroll } from "~/features/chat/use-focus-item-scroll";
import { withTimeMarkers } from "~/features/chat/time-markers";
import { useExpandedIds } from "~/features/chat/use-expanded-ids";
import { useFollowEnd } from "~/features/chat/use-follow-end";
import { useBotOfSession } from "~/state/bots-store";

interface MessagesTimelineProps {
  sessionId: string;
  items: Item[];
  running: boolean;
  error: string | null;
  bottomInset: number;
  showActivity: boolean;
  leading?: ReactNode;
}

export function MessagesTimeline({
  sessionId,
  items,
  running,
  error,
  bottomInset,
  showActivity,
  leading,
}: MessagesTimelineProps) {
  const { scrollRef, handleScroll, stopFollowing } = useFollowEnd(sessionId);
  const { expandedIds, toggle } = useExpandedIds();
  const computerStep = useBotOfSession(sessionId)?.computerStep ?? "";
  const rows = withTimeMarkers(
    buildTimelineRows({ items, running, error, expandedIds, showActivity, computerStep }),
  );
  const pages = pageView(items, pageVersion(items, running));
  useFocusItemScroll(scrollRef, rows.length, stopFollowing);

  if (rows.length === 0 && leading === undefined) {
    return <EmptyTimeline bottomInset={bottomInset} running={running} />;
  }

  return (
    <div
      ref={scrollRef}
      onScroll={handleScroll}
      className="messages-timeline-scroll topbar-scroll-fade relative min-h-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain [overflow-anchor:none]"
      style={{ paddingBottom: bottomInset }}
    >
      <div className="h-[var(--workspace-titlebar-scroll-fade-height)]" />
      {leading === undefined ? null : (
        <TimelineRowFrame spacingClassName="pb-4" itemId={undefined}>
          {leading}
        </TimelineRowFrame>
      )}
      {rows.map((row) => (
        <TimelineRowView key={row.id} row={row} pages={pages} onToggle={toggle} />
      ))}
      <div aria-hidden className="h-6" />
    </div>
  );
}
