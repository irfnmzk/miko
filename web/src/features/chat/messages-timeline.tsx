import { LegendList, type LegendListRef } from "@legendapp/list/react";
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";

import type { Item } from "~/api/types";
import { Button } from "~/components/ui/button";
import { EmptyTimeline } from "~/features/chat/empty-timeline";
import {
  canStartOlderPageLoad,
  olderPageBoundary,
  olderPageLoadStatus,
  type OlderPageLoadAttempt,
} from "~/features/chat/older-page-load";
import { pageView } from "~/features/pages/collect-pages";
import { pageVersion } from "~/features/pages/page-version";
import { TimelineRowFrame } from "~/features/chat/timeline-row-frame";
import {
  buildTimelineRows,
  timelineIsLive,
  timelineNeedsOlderItems,
} from "~/features/chat/timeline-rows";
import { TimelineRowView } from "~/features/chat/timeline-row-view";
import { useFocusItemScroll } from "~/features/chat/use-focus-item-scroll";
import { withTimeMarkers } from "~/features/chat/time-markers";
import { useExpandedIds } from "~/features/chat/use-expanded-ids";
import { useBotOfSession } from "~/state/bots-store";
import { useSessionsStore } from "~/state/sessions-store";
import { cancelItemsAround, loadItemsAround, loadNewerItems, loadOlderItems } from "~/state/sync";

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
  const olderLoadAttemptRef = useRef<OlderPageLoadAttempt | null>(null);
  const [olderLoadAttempt, setOlderLoadAttempt] = useState<OlderPageLoadAttempt | null>(null);
  const { expandedIds, expand, toggle } = useExpandedIds();
  const computerStep = useBotOfSession(sessionId)?.computerStep ?? "";
  const hasOlder = useSessionsStore((state) => state.hasOlderItems[sessionId] === true);
  const hasNewer = useSessionsStore((state) => state.hasNewerItems[sessionId] === true);
  const loadingOlder = useSessionsStore((state) => state.loadingOlderItems[sessionId] === true);
  const timelineRunning = timelineIsLive(running, hasNewer);
  const builtRows = buildTimelineRows({
    items,
    running: timelineRunning,
    error,
    expandedIds,
    showActivity,
    computerStep,
  });
  const rows = withTimeMarkers(builtRows);
  const needsOlder = timelineNeedsOlderItems(items, timelineRunning, builtRows);
  const pages = pageView(items, pageVersion(items, timelineRunning));
  const currentOlderBoundary = olderPageBoundary(sessionId, items[0]?.id);
  const currentOlderStatus = olderPageLoadStatus(olderLoadAttempt, currentOlderBoundary);
  useFocusItemScroll(listRef, sessionId, rows, expand, loadItemsAround, cancelItemsAround);

  const updateOlderLoadAttempt = useCallback((attempt: OlderPageLoadAttempt | null) => {
    olderLoadAttemptRef.current = attempt;
    setOlderLoadAttempt(attempt);
  }, []);

  const requestOlder = useCallback(
    (retry: boolean) => {
      const before = items[0]?.id;
      if (!hasOlder || loadingOlder || before === undefined) return;
      const boundary = olderPageBoundary(sessionId, before);
      if (!canStartOlderPageLoad(olderLoadAttemptRef.current, boundary, retry)) return;
      const attempt: OlderPageLoadAttempt = { scope: sessionId, boundary, status: "loading" };
      updateOlderLoadAttempt(attempt);
      void loadOlderItems(sessionId)
        .then((applied) => {
          if (olderLoadAttemptRef.current !== attempt) return;
          if (!applied) {
            updateOlderLoadAttempt(null);
            return;
          }
          updateOlderLoadAttempt({ ...attempt, status: "complete" });
        })
        .catch((loadError: unknown) => {
          if (olderLoadAttemptRef.current !== attempt) return;
          console.error("Could not load older chat history.", loadError);
          updateOlderLoadAttempt({ ...attempt, status: "failed" });
        });
    },
    [hasOlder, items, loadingOlder, sessionId, updateOlderLoadAttempt],
  );

  useEffect(
    () => () => {
      if (olderLoadAttemptRef.current?.scope === sessionId) {
        olderLoadAttemptRef.current = null;
      }
    },
    [sessionId],
  );

  useEffect(() => {
    if (!needsOlder || !hasOlder || loadingOlder) return;
    requestOlder(false);
  }, [hasOlder, loadingOlder, needsOlder, requestOlder]);

  if (rows.length === 0 && leading === undefined && !hasOlder && !loadingOlder) {
    return <EmptyTimeline bottomInset={bottomInset} running={timelineRunning} />;
  }

  return (
    <LegendList
      ref={listRef}
      data={rows}
      dataKey={sessionId}
      keyExtractor={(row) => row.id}
      renderItem={({ item: row }) => <TimelineRowView row={row} pages={pages} onToggle={toggle} />}
      estimatedItemSize={80}
      recycleItems={false}
      drawDistance={800}
      initialScrollAtEnd
      maintainScrollAtEnd
      maintainVisibleContentPosition={{ data: true, anchor: "start" }}
      onStartReached={() => requestOlder(false)}
      onEndReached={() => {
        loadNewerItems(sessionId).catch((loadError: unknown) => {
          console.error("Could not load newer chat history.", loadError);
        });
      }}
      ListHeaderComponent={
        <>
          <div className="h-[var(--workspace-titlebar-scroll-fade-height)]" />
          {currentOlderStatus === "failed" ? (
            <div className="mx-auto flex max-w-xl items-center justify-center gap-2 px-4 py-3 text-xs text-destructive">
              <span role="alert">Could not load older messages.</span>
              <Button size="xs" variant="outline" onClick={() => requestOlder(true)}>
                Retry
              </Button>
            </div>
          ) : null}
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
