import type { HighlighterTypes } from "@pierre/diffs";

import type { Appearance } from "~/lib/use-appearance";
import { readableLightThemeName } from "~/features/markdown/readable-light-theme";

export const preferredHighlighter: HighlighterTypes = "highlights";

const codeThemeNames: Record<Appearance, string> = {
  light: readableLightThemeName,
  dark: "pierre-dark",
};

export function codeThemeName(appearance: Appearance): string {
  return codeThemeNames[appearance];
}
