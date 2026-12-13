export type ComposerTriggerKind = "path" | "slash-command";

export interface ComposerTrigger {
  kind: ComposerTriggerKind;
  query: string;
  rangeStart: number;
  rangeEnd: number;
}

function isWhitespace(character: string): boolean {
  return /\s/.test(character);
}

function wordStartBefore(text: string, cursor: number): number {
  let index = cursor - 1;
  while (index >= 0 && !isWhitespace(text[index] ?? "")) index -= 1;
  return index + 1;
}

function isPathWord(text: string, wordStart: number, cursor: number): boolean {
  let wordEnd = cursor;
  while (wordEnd < text.length && !isWhitespace(text[wordEnd] ?? "")) wordEnd += 1;
  return /[/\\]/.test(text.slice(wordStart + 1, wordEnd));
}

function isLineReferenceQuery(query: string): boolean {
  return /[^:]:\d+(?:-\d+)?[^\w/\\]*$/u.test(query);
}

export function detectComposerTrigger(text: string, cursorInput: number): ComposerTrigger | null {
  const cursor = Math.max(0, Math.min(text.length, Math.floor(cursorInput)));
  const wordStart = wordStartBefore(text, cursor);
  const word = text.slice(wordStart, cursor);
  if (word.startsWith("/")) {
    if (isPathWord(text, wordStart, cursor)) return null;
    return { kind: "slash-command", query: word.slice(1), rangeStart: wordStart, rangeEnd: cursor };
  }
  if (!word.startsWith("@")) return null;
  const query = word.slice(1);
  if (query.includes("@") || isLineReferenceQuery(query)) return null;
  return { kind: "path", query, rangeStart: wordStart, rangeEnd: cursor };
}
