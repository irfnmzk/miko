import { useCallback, useEffect, useState } from "react";

import { listBotPages } from "~/api/client";
import type { Bot } from "~/api/types";
import { type BotPageView, botPageViews } from "~/features/pages/bot-page-view";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";
import { openPageDialog } from "~/state/page-dialog-store";
import { useSessionsStore } from "~/state/sessions-store";

const shownAtFirst = 5;

export function useBotPages(bot: Bot) {
  const tasks = useBotTasks(bot.id);
  const mainChatSize = useSessionsStore(
    (state) => state.itemsBySession[bot.sessionId]?.length ?? 0,
  );
  const refreshKey = `${tasks?.map((task) => task.updatedAt).join(",") ?? ""}|${mainChatSize}`;
  const [loaded, setLoaded] = useState<{ key: string; views: BotPageView[] }>({
    key: "",
    views: [],
  });
  const views = loaded.views;
  const [listOpen, setListOpen] = useState(false);

  useEffect(() => {
    let current = true;
    listBotPages(bot.id)
      .then((pages) => {
        if (current) setLoaded({ key: refreshKey, views: botPageViews(pages) });
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [bot.id, refreshKey]);

  const open = useCallback((view: BotPageView) => {
    setListOpen(false);
    openPageDialog({
      sessionId: view.sessionId,
      file: view.page.file,
      title: view.page.title,
      version: view.page.updatedAt,
    });
  }, []);

  return {
    pages: views,
    shown: views.slice(0, shownAtFirst),
    hiddenCount: Math.max(0, views.length - shownAtFirst),
    open,
    listOpen,
    setListOpen,
  };
}
