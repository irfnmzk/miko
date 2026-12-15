import { useMemo } from "react";

import { useBotsStore } from "~/state/bots-store";

export function useBotNames(): Map<string, string> {
  const bots = useBotsStore((state) => state.bots);
  return useMemo(() => new Map(bots.map((bot) => [bot.id, bot.name])), [bots]);
}
