import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import type { Item } from "~/api/types";
import {
  canStartOlderPageLoad,
  historyIsLoading,
  olderPageBoundary,
  olderPageLoadStatus,
  type OlderPageLoadAttempt,
} from "~/features/chat/older-page-load";
import {
  buildTimelineRows,
  timelineIsLive,
  timelineNeedsOlderItems,
} from "~/features/chat/timeline-rows";

import { describeError } from "@/api/connection";
import { listItems } from "@/api/endpoints";
import { groupFoldedRows, withoutFolds } from "@/chat/chat-rows";
import {
  appendItemPage,
  captureItemPageRequest,
  captureItemRefreshRequest,
  prependItemPage,
  refreshItemPage,
} from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { useBotActivityStore } from "@/settings/bot-activity-store";
import { useConnection } from "@/workspaces/server-context";

const noItems: Item[] = [];
const noPage = { hasOlder: false, hasNewer: false };

export function useChat(sessionId: string) {
  const connection = useConnection();
  const items = useLive((live) => live.itemsBySession[sessionId] ?? noItems);
  const page = useLive((live) => live.itemPagesBySession[sessionId] ?? noPage);
  const running = useLive((live) => live.sessions[sessionId]?.running === true);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const showActivity = useBotActivityStore((state) => state.show);
  const [expandedIds, setExpandedIds] = useState<ReadonlySet<string>>(new Set());
  const [olderLoadAttempt, setOlderLoadAttempt] = useState<OlderPageLoadAttempt | null>(null);
  const [loadingNewer, setLoadingNewer] = useState(false);
  const olderLoadAttemptRef = useRef<OlderPageLoadAttempt | null>(null);
  const olderLoadScope = JSON.stringify([connection.server, sessionId]);

  useEffect(() => {
    let current = true;
    const request = captureItemRefreshRequest(connection.server, sessionId);
    listItems(connection, sessionId)
      .then((loadedPage) => {
        if (!current) return;
        refreshItemPage(connection.server, sessionId, loadedPage, request);
        setLoaded(true);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't load the chat."));
      });
    return () => {
      current = false;
    };
  }, [connection, sessionId]);

  const timelineRunning = timelineIsLive(running, page.hasNewer);
  const timeline = useMemo(() => {
    const input = { items, running: timelineRunning, error: null, showActivity };
    const expanded = buildTimelineRows({ ...input, expandedIds });
    const collapsed = buildTimelineRows({ ...input, expandedIds: withoutFolds(expandedIds) });
    return { expanded, rows: groupFoldedRows(expanded, collapsed) };
  }, [items, timelineRunning, expandedIds, showActivity]);

  const updateOlderLoadAttempt = useCallback((attempt: OlderPageLoadAttempt | null) => {
    olderLoadAttemptRef.current = attempt;
    setOlderLoadAttempt(attempt);
  }, []);

  const requestOlder = useCallback(
    (retry: boolean) => {
      const before = items[0]?.id;
      if (!page.hasOlder || before === undefined) return;
      const boundary = olderPageBoundary(olderLoadScope, before);
      if (!canStartOlderPageLoad(olderLoadAttemptRef.current, boundary, retry)) return;
      const attempt: OlderPageLoadAttempt = {
        scope: olderLoadScope,
        boundary,
        status: "loading",
      };
      const request = captureItemPageRequest(connection.server, sessionId);
      updateOlderLoadAttempt(attempt);
      setError("");
      listItems(connection, sessionId, { before })
        .then((olderPage) => {
          if (olderLoadAttemptRef.current !== attempt) return;
          const applied = prependItemPage(connection.server, sessionId, before, olderPage, request);
          if (!applied) {
            updateOlderLoadAttempt(null);
            return;
          }
          updateOlderLoadAttempt({ ...attempt, status: "complete" });
        })
        .catch((failure: unknown) => {
          if (olderLoadAttemptRef.current !== attempt) return;
          setError(describeError(failure, "Couldn't load older messages."));
          updateOlderLoadAttempt({ ...attempt, status: "failed" });
        });
    },
    [connection, items, olderLoadScope, page.hasOlder, sessionId, updateOlderLoadAttempt],
  );

  const loadOlder = useCallback(() => requestOlder(false), [requestOlder]);
  const retryOlder = useCallback(() => requestOlder(true), [requestOlder]);

  const loadNewer = useCallback(() => {
    const after = items.at(-1)?.id;
    if (!page.hasNewer || after === undefined || loadingNewer) return;
    const request = captureItemPageRequest(connection.server, sessionId);
    setLoadingNewer(true);
    listItems(connection, sessionId, { after })
      .then((newerPage) => {
        appendItemPage(connection.server, sessionId, after, newerPage, request);
      })
      .catch((failure: unknown) => {
        setError(describeError(failure, "Couldn't load newer messages."));
      })
      .finally(() => {
        setLoadingNewer(false);
      });
  }, [connection, items, loadingNewer, page.hasNewer, sessionId]);

  const needsOlder = timelineNeedsOlderItems(items, timelineRunning, timeline.expanded);
  const currentOlderBoundary = olderPageBoundary(olderLoadScope, items[0]?.id);
  const currentOlderStatus = olderPageLoadStatus(olderLoadAttempt, currentOlderBoundary);

  useEffect(
    () => () => {
      if (olderLoadAttemptRef.current?.scope === olderLoadScope) {
        olderLoadAttemptRef.current = null;
      }
    },
    [olderLoadScope],
  );

  useEffect(() => {
    if (!loaded || !needsOlder || !page.hasOlder) return;
    loadOlder();
  }, [loadOlder, loaded, needsOlder, page.hasOlder]);

  function toggle(id: string): void {
    setExpandedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  return {
    rows: timeline.rows,
    running,
    loaded,
    error,
    toggle,
    loadOlder,
    loadNewer,
    retryOlder,
    historyLoadFailed: currentOlderStatus === "failed",
    loadingHistory: historyIsLoading(needsOlder, page.hasOlder, currentOlderStatus),
  };
}
