import type { UpdatePhase } from "@/updates/updates-store";

export interface UpdateRowText {
  label: string;
  value?: string;
  description?: string;
  pressable: boolean;
}

export function updateRowText(
  version: string,
  phase: UpdatePhase,
  progress: number,
  error: string,
): UpdateRowText {
  const label = `Update to ${version}`;
  if (phase === "permission") {
    return {
      label,
      description: "Allow miko to install apps, then come back here.",
      pressable: true,
    };
  }
  if (phase === "downloading") {
    return { label, value: `${progress}%`, description: "Downloading…", pressable: false };
  }
  if (phase === "installing") return { label, description: "Installing…", pressable: false };
  if (phase === "failed") return { label, description: error, pressable: true };
  return { label, description: "Download and install the new version.", pressable: true };
}
