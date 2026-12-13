import type { HighlighterTypes } from "@pierre/diffs";

import type { Appearance } from "~/lib/use-appearance";
import { readableLightThemeName } from "~/features/diff/readable-light-theme";

export const preferredHighlighter: HighlighterTypes = "highlights";

const diffThemeNames: Record<Appearance, string> = {
  light: readableLightThemeName,
  dark: "pierre-dark",
};

export function diffThemeName(appearance: Appearance): string {
  return diffThemeNames[appearance];
}
