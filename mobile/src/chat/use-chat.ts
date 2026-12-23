import { useEffect, useMemo, useState } from "react";

import type { Item } from "~/api/types";
import { buildTimelineRows } from "~/features/chat/timeline-rows";

import { describeError } from "@/api/connection";
import { listItems } from "@/api/endpoints";
import { replaceItems } from "@/live/live-store";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

const noItems: Item[] = [];

export function useChat(sessionId: string) {
  const connection = useConnection();
  const items = useLive((live) => live.itemsBySession[sessionId] ?? noItems);
  const running = useLive((live) => live.sessions[sessionId]?.running === true);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [expandedIds, setExpandedIds] = useState<ReadonlySet<string>>(new Set());

  useEffect(() => {
    let current = true;
    listItems(connection, sessionId)
      .then((loadedItems) => {
        if (!current) return;
        replaceItems(connection.server, sessionId, loadedItems);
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

  function toggle(id: string): void {
    setExpandedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  return { rows, running, loaded, error, toggle };
}
