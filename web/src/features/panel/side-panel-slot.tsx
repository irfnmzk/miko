import type { ReactNode } from "react";

import { SidePanelContext } from "~/features/panel/side-panel-context";
import type { SidePanelPhase } from "~/features/panel/side-panel-phase";

export function SidePanelSlot({
  phase,
  settle,
  children,
}: {
  phase: SidePanelPhase;
  settle: () => void;
  children: ReactNode;
}) {
  return <SidePanelContext value={{ phase, settle }}>{children}</SidePanelContext>;
}
