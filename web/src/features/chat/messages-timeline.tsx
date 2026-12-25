import { LegendList, type LegendListRef } from "@legendapp/list/react";
import { useRef, type ReactNode } from "react";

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
import { loadItemsAround, loadOlderItems } from "~/state/sync";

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
  const listRef = useRef<LegendListRef>(null);
  const { expandedIds, expand, toggle } = useExpandedIds();
  const rows = withTimeMarkers(
    buildTimelineRows({ items, running, error, expandedIds, showActivity }),
  );
  const pages = pageView(items, pageVersion(items, running));
  useFocusItemScroll(listRef, sessionId, rows, expand, loadItemsAround);

  if (rows.length === 0 && leading === undefined) {
    return <EmptyTimeline bottomInset={bottomInset} running={running} />;
  }

  return (
    <LegendList
      ref={listRef}
      data={rows}
      dataKey={sessionId}
      keyExtractor={(row) => row.id}
      renderItem={({ item: row }) => <TimelineRowView row={row} pages={pages} onToggle={toggle} />}
      estimatedItemSize={80}
      recycleItems
      drawDistance={800}
      initialScrollAtEnd
      maintainScrollAtEnd
      maintainVisibleContentPosition={{ data: true, anchor: "start" }}
      onStartReached={() => {
        loadOlderItems(sessionId).catch((loadError: unknown) => {
          console.error("Could not load older chat history.", loadError);
        });
      }}
      ListHeaderComponent={
        <>
          <div className="h-[var(--workspace-titlebar-scroll-fade-height)]" />
          {leading === undefined ? null : (
            <TimelineRowFrame spacingClassName="pb-4" itemId={undefined}>
              {leading}
            </TimelineRowFrame>
          )}
        </>
      }
      ListFooterComponent={<div aria-hidden className="h-6" />}
      className="messages-timeline-scroll topbar-scroll-fade relative min-h-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-y-contain [overflow-anchor:none]"
      style={{ paddingBottom: bottomInset }}
    />
  );
}
