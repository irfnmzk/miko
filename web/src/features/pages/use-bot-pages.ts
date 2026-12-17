import { useCallback, useMemo, useState } from "react";

import type { Bot } from "~/api/types";
import { collectPages, type ListedPage, samePages } from "~/features/pages/collect-pages";
import { pageOrigins } from "~/features/pages/page-origin";
import { pageVersion } from "~/features/pages/page-version";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";
import { openPageDialog } from "~/state/page-dialog-store";
import { useSessionsStore } from "~/state/sessions-store";

const noItems: never[] = [];
const shownAtFirst = 5;

export function useBotPages(bot: Bot) {
  const items = useSessionsStore((state) => state.itemsBySession[bot.sessionId]) ?? noItems;
  const tasks = useBotTasks(bot.id);
  const fresh = useMemo(() => collectPages(items), [items]);
  const [stable, setStable] = useState(fresh);
  const changed = !samePages(stable, fresh);
  if (changed) setStable(fresh);
  const pages = changed ? fresh : stable;
  const origins = useMemo(() => pageOrigins(pages, tasks ?? []), [pages, tasks]);
  const [listOpen, setListOpen] = useState(false);
  const version = pageVersion(items, false);

  const open = useCallback(
    (page: ListedPage) => {
      setListOpen(false);
      openPageDialog({ sessionId: bot.sessionId, file: page.file, title: page.title, version });
    },
    [bot.sessionId, version],
  );

  return {
    pages,
    shown: pages.slice(0, shownAtFirst),
    hiddenCount: Math.max(0, pages.length - shownAtFirst),
    origins,
    open,
    listOpen,
    setListOpen,
  };
}
