import type { IconButtonVariant } from "@/ui/icon-button-props";

export interface ComposerButton {
  stop: boolean;
  variant: IconButtonVariant;
}

export function composerButton(running: boolean, empty: boolean): ComposerButton {
  if (running && empty) return { stop: true, variant: "danger" };
  return { stop: false, variant: "primary" };
}
