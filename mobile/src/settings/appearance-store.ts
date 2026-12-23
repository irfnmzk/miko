import { Uniwind } from "uniwind";
import { create } from "zustand";

import { readSecret, writeSecret } from "@/workspaces/secret-storage";

export const appearances = ["system", "light", "dark"] as const;

export type Appearance = (typeof appearances)[number];

export const appearanceLabels: Record<Appearance, string> = {
  system: "System",
  light: "Light",
  dark: "Dark",
};

const appearanceKey = "appearance";

export const useAppearanceStore = create<{ appearance: Appearance }>(() => ({
  appearance: "system",
}));

function isAppearance(value: string | null): value is Appearance {
  return appearances.some((appearance) => appearance === value);
}

function apply(appearance: Appearance): void {
  Uniwind.setTheme(appearance);
  useAppearanceStore.setState({ appearance });
}

export async function loadAppearance(): Promise<void> {
  const saved = await readSecret(appearanceKey);
  if (isAppearance(saved)) apply(saved);
}

export async function chooseAppearance(appearance: Appearance): Promise<void> {
  apply(appearance);
  await writeSecret(appearanceKey, appearance);
}
