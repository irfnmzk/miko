import { useState } from "react";

import { itemsOnScreen, screenCount, screenRange } from "~/lib/screens";

export function useScreens<Entry>(items: readonly Entry[]) {
  const [screen, setScreen] = useState(0);
  const screens = screenCount(items.length);
  const current = Math.min(screen, screens - 1);

  return {
    shown: itemsOnScreen(items, current),
    range: screenRange(items.length, current),
    hasPrevious: current > 0,
    hasNext: current < screens - 1,
    previous: () => setScreen(current - 1),
    next: () => setScreen(current + 1),
    reset: () => setScreen(0),
  };
}
