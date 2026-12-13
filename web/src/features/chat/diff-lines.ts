import type { Diff } from "~/api/types";

export type DiffLineKind = "context" | "deletion" | "addition";

export interface DiffLine {
  key: string;
  kind: DiffLineKind;
  text: string;
}

const contextLineCount = 2;

function splitLines(text: string): string[] {
  if (text.length === 0) return [];
  return text.replace(/\n$/, "").split("\n");
}

function sharedPrefixLength(before: string[], after: string[]): number {
  let length = 0;
  while (length < before.length && length < after.length && before[length] === after[length]) {
    length += 1;
  }
  return length;
}

function sharedSuffixLength(before: string[], after: string[], prefixLength: number): number {
  let length = 0;
  while (
    length < before.length - prefixLength &&
    length < after.length - prefixLength &&
    before[before.length - 1 - length] === after[after.length - 1 - length]
  ) {
    length += 1;
  }
  return length;
}

function linesOf(kind: DiffLineKind, texts: string[], firstLine: number): DiffLine[] {
  return texts.map((text, offset) => ({ key: `${kind}:${firstLine + offset}`, kind, text }));
}

export function diffLines(diff: Diff): DiffLine[] {
  const before = splitLines(diff.oldText);
  const after = splitLines(diff.newText);
  const prefixLength = sharedPrefixLength(before, after);
  const suffixLength = sharedSuffixLength(before, after, prefixLength);
  const leadingStart = Math.max(0, prefixLength - contextLineCount);
  const trailingStart = before.length - suffixLength;
  return [
    ...linesOf("context", before.slice(leadingStart, prefixLength), leadingStart),
    ...linesOf("deletion", before.slice(prefixLength, trailingStart), prefixLength),
    ...linesOf("addition", after.slice(prefixLength, after.length - suffixLength), prefixLength),
    ...linesOf(
      "context",
      before.slice(trailingStart, trailingStart + contextLineCount),
      trailingStart,
    ),
  ];
}

export function diffLineCounts(lines: DiffLine[]): { additions: number; deletions: number } {
  return {
    additions: lines.filter((line) => line.kind === "addition").length,
    deletions: lines.filter((line) => line.kind === "deletion").length,
  };
}
