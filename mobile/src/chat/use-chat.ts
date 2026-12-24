import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import type { Item } from "~/api/types";
import { buildTimelineRows } from "~/features/chat/timeline-rows";

import { describeError } from "@/api/connection";
import { listItems } from "@/api/endpoints";
import { prependItems, replaceItems } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

const noItems: Item[] = [];

export function useChat(sessionId: string) {
  const connection = useConnection();
  const items = useLive((live) => live.itemsBySession[sessionId] ?? noItems);
  const running = useLive((live) => live.sessions[sessionId]?.running === true);
  const [loaded, setLoaded] = useState(false);
  const [hasMore, setHasMore] = useState(false);
  const [error, setError] = useState("");
  const [expandedIds, setExpandedIds] = useState<ReadonlySet<string>>(new Set());
  const loadingOlder = useRef(false);

  useEffect(() => {
    let current = true;
    listItems(connection, sessionId)
      .then((page) => {
        if (!current) return;
        replaceItems(connection.server, sessionId, page.items);
        setHasMore(page.hasMore);
        setLoaded(true);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't load the chat."));
      });
    return () => {
      current = false;
    };
  }, [connection, sessionId]);

  const rows = useMemo(
    () => buildTimelineRows({ items, running, error: null, expandedIds, showActivity: false }),
    [items, running, expandedIds],
  );

  const loadOlder = useCallback(() => {
    const before = items[0]?.id;
    if (!hasMore || before === undefined || loadingOlder.current) return;
    loadingOlder.current = true;
    listItems(connection, sessionId, { before })
      .then((page) => {
        prependItems(connection.server, sessionId, page.items);
        setHasMore(page.hasMore);
      })
      .catch((failure: unknown) => {
        setError(describeError(failure, "Couldn't load older messages."));
      })
      .finally(() => {
        loadingOlder.current = false;
      });
  }, [connection, hasMore, items, sessionId]);

  function toggle(id: string): void {
    setExpandedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  return { rows, running, loaded, error, toggle, loadOlder };
}
