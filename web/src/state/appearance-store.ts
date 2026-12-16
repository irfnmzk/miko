import { create } from "zustand";

export const appearances = ["system", "light", "dark"] as const;

export type Appearance = (typeof appearances)[number];

const storageKey = "miko:appearance";

export function toAppearance(value: unknown): Appearance {
  return appearances.find((appearance) => appearance === value) ?? "system";
}

function readAppearance(): Appearance {
  try {
    return toAppearance(localStorage.getItem(storageKey));
  } catch {
    return "system";
  }
}

function writeAppearance(appearance: Appearance) {
  try {
    localStorage.setItem(storageKey, appearance);
  } catch (error) {
    console.error("Could not remember the appearance setting.", error);
  }
}

export const useAppearanceStore = create<{ appearance: Appearance }>(() => ({
  appearance: readAppearance(),
}));

export function setAppearance(appearance: Appearance) {
  useAppearanceStore.setState({ appearance });
  writeAppearance(appearance);
}
