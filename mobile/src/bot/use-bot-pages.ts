import { useEffect, useState } from "react";

import type { BotPage } from "~/api/types";

import { listBotPages } from "@/api/endpoints";
import { useConnection } from "@/workspaces/server-context";

export function useBotPages(botId: string): BotPage[] | null {
  const connection = useConnection();
  const [pages, setPages] = useState<BotPage[] | null>(null);

  useEffect(() => {
    let current = true;
    listBotPages(connection, botId)
      .then((loaded) => {
        if (current) setPages(loaded);
      })
      .catch(() => {
        if (current) setPages([]);
      });
    return () => {
      current = false;
    };
  }, [connection, botId]);

  return pages;
}
