import { type AnimationEvent, createContext, useContext } from "react";

import { type SidePanelPhase, sidePanelPhaseClassName } from "~/features/panel/side-panel-phase";

interface SidePanelState {
  phase: SidePanelPhase;
  settle: () => void;
}

export const SidePanelContext = createContext<SidePanelState>({ phase: "open", settle: () => {} });

export function useSidePanelMotion() {
  const { phase, settle } = useContext(SidePanelContext);
  return {
    className: sidePanelPhaseClassName(phase),
    onAnimationEnd: (event: AnimationEvent<HTMLElement>) => {
      if (event.target === event.currentTarget) settle();
    },
  };
}
