export type SidePanelPhase = "entering" | "open" | "swapped" | "leaving";

export interface ShownPanel {
  key: string;
  phase: SidePanelPhase;
}

export function nextShownPanel(
  shown: ShownPanel | null,
  panelKey: string | null,
  reduceMotion: boolean,
): ShownPanel | null {
  if (panelKey === null) {
    if (shown === null || shown.phase === "leaving") return shown;
    return reduceMotion ? null : { key: shown.key, phase: "leaving" };
  }
  if (shown !== null && shown.key === panelKey && shown.phase !== "leaving") return shown;
  if (reduceMotion) return { key: panelKey, phase: "open" };
  if (shown === null || shown.phase === "leaving") return { key: panelKey, phase: "entering" };
  return { key: panelKey, phase: "swapped" };
}

export function settledPanel(shown: ShownPanel | null): ShownPanel | null {
  if (shown === null || shown.phase === "leaving") return null;
  return { key: shown.key, phase: "open" };
}

const phaseClassNames: Record<SidePanelPhase, string> = {
  entering: "md:animate-panel-push-in max-md:animate-panel-in",
  open: "",
  swapped: "animate-panel-in",
  leaving: "md:animate-panel-push-out max-md:animate-panel-out",
};

export function sidePanelPhaseClassName(phase: SidePanelPhase): string {
  return phaseClassNames[phase];
}
