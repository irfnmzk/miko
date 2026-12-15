import { getSharedHighlighter } from "@pierre/diffs";
import { useEffect, useState } from "react";

import { codeThemeName, preferredHighlighter } from "~/features/markdown/code-theme";
import { useAppearance } from "~/lib/use-appearance";

const plainLanguages = new Set(["", "text", "txt", "plain", "plaintext"]);
const maxHighlightedChars = 100_000;

interface Highlighted {
  style: string;
  html: string;
}

export function useHighlightedCode(code: string, language: string): string | null {
  const appearance = useAppearance();
  const [highlighted, setHighlighted] = useState<Highlighted | null>(null);
  const lang = language.toLowerCase();
  const skip = plainLanguages.has(lang) || code.length > maxHighlightedChars;
  const theme = codeThemeName(appearance);
  const style = `${theme}\u0000${lang}`;

  useEffect(() => {
    if (skip) return undefined;
    let cancelled = false;
    getSharedHighlighter({ themes: [theme], langs: [lang], preferredHighlighter })
      .then((highlighter) => {
        if (cancelled) return;
        setHighlighted({ style, html: highlighter.codeToHtml(code, { lang, theme }) });
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [skip, theme, lang, code, style]);

  if (skip || highlighted?.style !== style) return null;
  return highlighted.html;
}
