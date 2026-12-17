import { useState } from "react";

import { nextShownPanel, settledPanel, type ShownPanel } from "~/features/panel/side-panel-phase";
import { useMediaQuery } from "~/lib/use-media-query";

const reducedMotionQuery = "(prefers-reduced-motion: reduce)";

export function useSidePanelSlot(panelKey: string | null) {
  const reduceMotion = useMediaQuery(reducedMotionQuery);
  const [shown, setShown] = useState<ShownPanel | null>(
    panelKey === null ? null : { key: panelKey, phase: "open" },
  );
  const next = nextShownPanel(shown, panelKey, reduceMotion);
  if (next !== shown) setShown(next);

  return {
    shownKey: next?.key ?? null,
    phase: next?.phase ?? "open",
    settle: () => setShown((current) => settledPanel(current)),
  };
}
