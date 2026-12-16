import { useMemo } from "react";

import type { Bot } from "~/api/types";
import { ownBots } from "~/features/members/own-bots";
import { useBotsStore } from "~/state/bots-store";
import { useMyId } from "~/state/me-store";

export function useOwnBots(): Bot[] {
  const bots = useBotsStore((state) => state.bots);
  const myId = useMyId();
  return useMemo(() => ownBots(bots, myId), [bots, myId]);
}
